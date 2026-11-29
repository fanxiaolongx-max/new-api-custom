/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/

package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestONTFeatureDecodingHelpers(t *testing.T) {
	assert.Equal(t, `{"src1":1,"dest":2}`, decodeHWHexString(`\x7b\x22src1\x22:1,\x22dest\x22:2\x7d`))
	assert.Equal(t, "192.168.100.5", uint32StrToIPv4("3232261125"))
	assert.Equal(t, "192.168.1.40", uint32StrToIPv4("192.168.1.40"))
	assert.Equal(t, "", uint32StrToIPv4("0"))
	assert.Equal(t, "AA:BB:CC:DD:EE:FF", formatONTMacDigits("aabbccddeeff"))

	speed, label := mapONTEthSpeed("6")
	assert.Equal(t, 5000, speed)
	assert.Equal(t, "5 Gbps", label)
	speed, label = mapONTEthSpeed("3")
	assert.Equal(t, 2500, speed)
	assert.Equal(t, "2.5 Gbps", label)
	speed, label = mapONTEthSpeed("4")
	assert.Equal(t, 10000, speed)
	assert.Equal(t, "10 Gbps", label)
	assert.Equal(t, "full", mapONTEthDuplex("1"))
	assert.Equal(t, "half", mapONTEthDuplex("0"))

	assert.Equal(t, uint64((1<<32)+500), parseONTUint64Pair("500", "1"))
}

func TestONTFeatureParsersExtractAllFourteenPages(t *testing.T) {
	sources := map[string]ontCollectedSource{
		ontPageOptic: {
			Path:   ontPageOptic,
			Status: http.StatusOK,
			Records: []ONTRecord{
				{Name: "stOpticInfo", Fields: map[string]string{
					"LinkStatus": "up", "LosStatus": "0", "transOpticPower": "2.35", "revOpticPower": "-14.95",
					"voltage": "3287", "temperature": "41", "bias": "8",
					"VendorName": "HUAWEI", "VendorSN": "HW1234", "DateCode": "240101",
					"TxWaveLength": "1310", "RxWaveLength": "1490", "MaxTxDistance": "20",
				}},
				{Name: "stOltOpticInfo", Fields: map[string]string{"BudgetClass": "Class B+", "TxPower": "4.2", "PONIdentifier": "OLT-01"}},
				{Name: "stStats", Fields: map[string]string{"BytesSent": "100", "BytesReceived": "200", "PacketsSent": "10", "PacketsReceived": "20", "ErrorsSent": "0", "ErrorsReceived": "1", "DiscardPacketsReceived": "2"}},
			},
		},
		ontPageEth: {
			Path:   ontPageEth,
			Status: http.StatusOK,
			Records: []ONTRecord{
				{Name: "DevicelanMac", Fields: map[string]string{"LanMac": "11:22:33:44:55:66", "WLANMac": "11:22:33:44:55:67"}},
				{Name: "stConfigPort", Fields: map[string]string{"X_HW_MainUpPort": "PON", "typpon": "GPON"}},
				{Name: "geinfo", Fields: map[string]string{"domain": "InternetGatewayDevice.X_HW_DEBUG.AMP.LANPort.1.CommonConfig", "Status": "1", "Mode": "1", "Speed": "3"}},
				{Name: "lanstats", Fields: map[string]string{"domain": "InternetGatewayDevice.X_HW_DEBUG.AMP.LANPort.1.Statistics", "txPackets": "10", "txPackets_H": "0", "rxPackets": "20", "rxPackets_H": "0", "txGoodBytes": "1024", "txGoodBytes_H": "1", "txBadBytes": "0", "rxGoodBytes": "2048", "rxGoodBytes_H": "0", "rxBadBytes": "0"}},
				{Name: "IncorrectStats", Fields: map[string]string{"domain": "InternetGatewayDevice.X_HW_DEBUG.AMP.LANPort.1.Statistics", "RcvFrame_Undersize": "1", "RcvTooLong": "2", "RcvJabbersFrame": "1", "RcvFcsErrFrame": "2", "RcvAlignErrFrame": "3", "MacRxErrFrame": "0", "CarrierSenseErrCnt": "1", "ExcessCollisionFrame": "2", "MacSendErrFrame": "0"}},
			},
		},
		ontPageDevice: {
			Path:   ontPageDevice,
			Status: http.StatusOK,
			Records: []ONTRecord{
				{Name: "stDeviceInfo", Fields: map[string]string{"ModelName": "HG8145V5", "SerialNumber": "48575443AABBCCDD", "HardwareVersion": "155D.A", "SoftwareVersion": "V5R022C10S445", "DeviceAlias": "Lab-ONT"}},
				{Name: "OntInfo", Fields: map[string]string{"ONTID": "5", "Status": "O5"}},
			},
		},
		ontPageCollect: {
			Path:        ontPageCollect,
			Status:      http.StatusOK,
			ExtraBodies: map[string]string{"status": "2", "progress": "100"},
		},
		ontPageMirrorPort: {
			Path:   ontPageMirrorPort,
			Status: http.StatusOK,
			Body:   `var ontPonMode = 'GPON';`,
			Records: []ONTRecord{
				{Name: "TopoInfo", Fields: map[string]string{"EthNum": "4"}},
			},
			ExtraBodies: map[string]string{"getmirrorport": `\x7b\x22src1\x22:1,\x22src2\x22:10,\x22dest\x22:2,\x22type\x22:2,\x22time\x22:15,\x22expr\x22:11\x7d`},
		},
		ontPageRemoteMirror: {
			Path:   ontPageRemoteMirror,
			Status: http.StatusOK,
			Body:   `var CfgMode = 'TEDATA2'; var MirrorStart = '1'; var CoreDumpdisplayFlag = '0';`,
			Records: []ONTRecord{
				{Name: "stClassificationArr", Fields: map[string]string{"X_HW_Mirror": "1", "ClassInterface": "InternetGatewayDevice.LANDevice.1.LANEthernetInterfaceConfig.1", "X_HW_Dircetion": "inbound"}},
				{Name: "GeInfo", Fields: map[string]string{"Domain": "InternetGatewayDevice.X_HW_DEBUG.AMP.LANPort.1.CommonConfig", "Status": "1"}},
				{Name: "stWlanWifi", Fields: map[string]string{"domain": "InternetGatewayDevice.LANDevice.1.WLANConfiguration.1", "ssid": "Lab-5G", "name": "ath1"}},
			},
			ExtraBodies: map[string]string{"getchunkedcapt": `\x7b\x22Status\x22:1,\x22CaptMaxMin\x22:30,\x22CaptedMin\x22:5,\x22BytesNum\x22:65536,\x22CaptType\x22:2\x7d`},
		},
		ontPageLED: {
			Path:   ontPageLED,
			Status: http.StatusOK,
			Body:   `var EnableLedSwitch = '2';`,
			Records: []ONTRecord{
				{Name: "stLedOffTimeInfo", Fields: map[string]string{"domain": "InternetGatewayDevice.X_HW_SSMPPDT.Deviceinfo.X_HW_LedOffTime.1", "StartTime": "23:00", "EndTime": "07:00"}},
			},
		},
		ontPageUSBHost: {
			Path:   ontPageUSBHost,
			Status: http.StatusOK,
			Records: []ONTRecord{
				{Name: "stLanHostInfo", Fields: map[string]string{"ipaddr": "192.168.100.1", "enable": "1"}},
				{Name: "stUsbDevice", Fields: map[string]string{"DeviceList": "usb1_1|usb2_1"}},
				{Name: "stFtpSrvCfg", Fields: map[string]string{"domain": "InternetGatewayDevice.X_HW_ServiceManage", "enable": "1", "username": "ftpuser", "ftpport": "2121", "rootdirpath": "/mnt/usb1_1"}},
				{Name: "stSftpSrvCfg", Fields: map[string]string{"Domain": "InternetGatewayDevice.X_HW_SFTP.X_HW_SFTP_ServerInfo", "SftpEnable": "1", "SftpPort": "2222", "SftpLANEnable": "1", "SftpWANEnable": "0", "SftpStatus": "1", "SftpMaxIdleDur": "600", "SftpMaxDuration": "3600", "SftpEnableTime": "90"}},
				{Name: "stSftpClientInfo", Fields: map[string]string{"Domain": "InternetGatewayDevice.X_HW_SFTP.X_HW_SFTP_ClientInfo.1", "SftpEnable": "1", "Username": "ro", "SftpRoorDir": "/mnt/usb1_1", "Permission": "1"}},
				{Name: "stSftpClientInfo", Fields: map[string]string{"Domain": "InternetGatewayDevice.X_HW_SFTP.X_HW_SFTP_ClientInfo.2", "SftpEnable": "1", "Username": "rw", "SftpRoorDir": "/mnt/usb2_1", "Permission": "0"}},
			},
		},
		ontPageDLNA: {
			Path:   ontPageDLNA,
			Status: http.StatusOK,
			Records: []ONTRecord{
				{Name: "stDlnaService", Fields: map[string]string{"Enable": "1", "ShareAllPath": "0"}},
				{Name: "stDlnaDirectory", Fields: map[string]string{"domain": "InternetGatewayDevice.Services.X_HW_DmsService.Directory.1", "Active": "1", "ContentDirectory": "/mnt/usb1_1/media", "ContentDirectoryUTF": "/mnt/usb1_1/media"}},
			},
		},
		ontPageLANPublicIP: {
			Path:   ontPageLANPublicIP,
			Status: http.StatusOK,
			Records: []ONTRecord{
				{Name: "stLanPublicIPClass", Fields: map[string]string{"domain": "InternetGatewayDevice.LANDevice.1.LANHostConfigManagement.X_HW_PublicIPInterface.1", "Enable": "1", "IPAddress": "198.51.100.10", "SubnetMask": "255.255.255.248"}},
			},
		},
		ontPageEasyMesh: {
			Path:   ontPageEasyMesh,
			Status: http.StatusOK,
			Body:   "var fitApFt = '0'; var fitApEnable = '0'; var staInfo = '\\x7b\\x22mac_address\\x22:\\x22AA:BB:CC:DD:EE:01\\x22,\\x22link\\x22:\\x22Ethernet\\x22,\\x22child_devices\\x22:[\\x7b\\x22mac_address\\x22:\\x22AA:BB:CC:DD:EE:02\\x22,\\x22link\\x22:\\x225G\\x22,\\x22station_info\\x22:[\\x7b\\x22station_mac\\x22:\\x2211:22:33:44:55:66\\x22,\\x22link\\x22:\\x225G\\x22\\x7d]\\x7d]\\x7d';",
			Records: []ONTRecord{
				{Name: "stEasyMeshInfo", Fields: map[string]string{"enable": "1"}},
				{Name: "EasyMeshInfo", Fields: map[string]string{"Em2GRssiThreshold": "-72", "Em5GRssiThreshold": "-68"}},
			},
		},
		"/html/bbsp/waninfo/waninfo.asp": {
			Path:   "/html/bbsp/waninfo/waninfo.asp",
			Status: http.StatusOK,
			Records: []ONTRecord{
				{Name: "WANConnection", Fields: map[string]string{"domain": "InternetGatewayDevice.WANDevice.1.WANConnectionDevice.1.WANPPPConnection.1", "Name": "INTERNET_R_VID_100", "wanMode": "IP_Routed", "ServiceList": "INTERNET", "IPv4Enable": "1"}},
				{Name: "WANConnection", Fields: map[string]string{"domain": "InternetGatewayDevice.WANDevice.1.WANConnectionDevice.2.WANIPConnection.1", "Name": "TR069_VOIP", "wanMode": "IP_Routed", "ServiceList": "TR069_VOIP", "IPv4Enable": "1"}},
			},
		},
		ontPageDDNS: {
			Path:   ontPageDDNS,
			Status: http.StatusOK,
			Records: []ONTRecord{
				{Name: "stDdns", Fields: map[string]string{"domain": "InternetGatewayDevice.WANDevice.1.WANConnectionDevice.1.WANPPPConnection.1.X_HW_DDNSConfiguration.1", "DDNSCfgEnabled": "1", "DDNSProvider": "no-ip", "DDNSUsername": "user1", "ServicePort": "8245", "DDNSDomainName": "noip.com", "DDNSHostName": "home.ddns.net", "Status": "Up", "LastError": "None"}},
			},
		},
		ontPageUPnP: {
			Path:   ontPageUPnP,
			Status: http.StatusOK,
			Body:   `var enblMainUpnp = '1'; var enblSlvUpnp = '1';`,
			Records: []ONTRecord{
				{Name: "stUpnpPortMapping", Fields: map[string]string{"PortMappingEnabled": "1", "PortMappingLeaseDuration": "3600", "RemoteHost": "0", "ExternalPort": "51820", "InternalPort": "51820", "PortMappingProtocol": "UDP", "InternalClient": "3232261130", "PortMappingDescription": "WireGuard"}},
			},
		},
		ontPageDoS: {
			Path:   ontPageDoS,
			Status: http.StatusOK,
			Body:   `var FltsecLevel = 'CUSTOM'; var CfgModeWord = 'EGVDF2'; var PortScanEnable = '1';`,
			Records: []ONTRecord{
				{Name: "stDos", Fields: map[string]string{"SynFloodEn": "1", "IcmpEchoReplyEn": "1", "LandEn": "1", "FragmentFloodEn": "1"}},
			},
		},
	}

	f := buildONTFeaturesFromSources(sources)
	require.NotNil(t, f)

	require.NotNil(t, f.Optic)
	assert.Equal(t, "-14.95", f.Optic.RevOpticPower)
	assert.Equal(t, "Class B+", f.Optic.OltBudgetClass)

	require.NotNil(t, f.Ethernet)
	assert.Equal(t, "11:22:33:44:55:67", f.Ethernet.WLanMAC)
	require.Len(t, f.Ethernet.Ports, 1)
	assert.Equal(t, "2.5 Gbps", f.Ethernet.Ports[0].SpeedLabel)
	assert.Equal(t, uint64((1<<32)+1024), f.Ethernet.Ports[0].TXBytes)
	assert.Equal(t, uint64(4), f.Ethernet.Ports[0].RXErrors)
	assert.Equal(t, uint64(7), f.Ethernet.Ports[0].RXDrops)
	assert.Equal(t, uint64(3), f.Ethernet.Ports[0].TXDrops)

	require.NotNil(t, f.Device)
	assert.Equal(t, "Lab-ONT", f.Device.DeviceAlias)
	assert.Equal(t, "O5", f.Device.ONTStatus)

	require.NotNil(t, f.Collect)
	assert.Equal(t, "ready", f.Collect.State)
	assert.True(t, f.Collect.DownloadReady)

	require.NotNil(t, f.MirrorPort)
	assert.True(t, f.MirrorPort.Active)
	assert.Equal(t, 10, f.MirrorPort.Src2)
	assert.Equal(t, 11, f.MirrorPort.RemainingMinutes)

	require.NotNil(t, f.RemoteMirror)
	assert.True(t, f.RemoteMirror.RemoteMirrorSupported)
	assert.True(t, f.RemoteMirror.ChunkedSupported)
	assert.False(t, f.RemoteMirror.ChunkedDownloadSupported)
	assert.True(t, f.RemoteMirror.MirrorActive)
	assert.Equal(t, "inbound", f.RemoteMirror.Direction)
	assert.Len(t, f.RemoteMirror.Interfaces, 2)
	assert.Equal(t, "LAN 1", f.RemoteMirror.Interfaces[0].Label)
	assert.True(t, f.RemoteMirror.ChunkedActive)
	assert.Equal(t, "Voice", f.RemoteMirror.ChunkedMode)

	require.NotNil(t, f.LED)
	assert.Equal(t, "ForbidDelay", f.LED.Mode)
	require.Len(t, f.LED.Schedules, 1)

	require.NotNil(t, f.USB)
	assert.False(t, f.USB.SambaSupported)
	assert.Equal(t, []string{"usb1_1", "usb2_1"}, f.USB.Devices)
	assert.Equal(t, 2121, f.USB.FTP.Port)
	assert.Equal(t, "UP", f.USB.SFTP.Status)
	require.Len(t, f.USB.SFTPClients, 2)
	assert.Equal(t, "read_only", f.USB.SFTPClients[0].Permission)
	assert.Equal(t, "read_write", f.USB.SFTPClients[1].Permission)

	require.NotNil(t, f.DLNA)
	assert.True(t, f.DLNA.Enabled)
	require.Len(t, f.DLNA.Directories, 1)

	require.NotNil(t, f.LANPublicIP)
	require.Len(t, f.LANPublicIP.Instances, 1)
	assert.Equal(t, "198.51.100.10", f.LANPublicIP.Instances[0].IPAddress)

	require.NotNil(t, f.EasyMesh)
	assert.True(t, f.EasyMesh.Enabled)
	require.NotNil(t, f.EasyMesh.Topology)
	assert.Equal(t, "AA:BB:CC:DD:EE:01", f.EasyMesh.Topology.MAC)
	require.Len(t, f.EasyMesh.Topology.Children, 1)
	require.Len(t, f.EasyMesh.Topology.Children[0].Stations, 1)

	require.NotNil(t, f.DDNS)
	require.Len(t, f.DDNS.WANOptions, 1)
	assert.Equal(t, "INTERNET_R_VID_100", f.DDNS.WANOptions[0].Name)
	require.Len(t, f.DDNS.Rules, 1)
	assert.Equal(t, "INTERNET_R_VID_100", f.DDNS.Rules[0].WANName)

	require.NotNil(t, f.UPnP)
	assert.True(t, f.UPnP.Enabled)
	require.Len(t, f.UPnP.PortMappings, 1)
	assert.Equal(t, "192.168.100.10", f.UPnP.PortMappings[0].InternalClient)

	require.NotNil(t, f.DoS)
	assert.True(t, f.DoS.Editable)
	assert.True(t, f.DoS.PortScanSupported)
	assert.True(t, f.DoS.PortScan)
	assert.True(t, f.DoS.SynFlood)
}

func TestONTActionValidationsRejectInvalidInputs(t *testing.T) {
	_, err := ApplyONTMirrorPort(ONTMirrorPortInput{Enable: true, Src1: 1, Dest: 1, TimeMinutes: 15})
	require.ErrorContains(t, err, "source ports must differ from destination port")

	_, err = ApplyONTMirrorPort(ONTMirrorPortInput{Enable: true, Src1: 1, Dest: 2, TimeMinutes: 99})
	require.ErrorContains(t, err, "duration")

	_, err = ApplyONTRemoteMirror(ONTRemoteMirrorInput{Action: "start", SourceIP: "bad-ip", DestIP: "192.168.100.50", Direction: "ALL", Interface: "ALL"})
	require.ErrorContains(t, err, "IPv4 addresses are required")

	_, err = ApplyONTChunkedCapture(ONTChunkedCaptureInput{Action: "start", Mode: "Internet", MaxMinutes: 2})
	require.ErrorContains(t, err, "5 and 43200")

	_, err = ApplyONTLEDMode(ONTLEDModeInput{Mode: "Disco"})
	require.ErrorContains(t, err, "Enable, Forbid, or ForbidDelay")

	_, err = SaveONTLEDSchedule(ONTLEDScheduleInput{StartTime: "23:00", EndTime: "07:00"})
	require.ErrorContains(t, err, "later than start time")

	_, err = ApplyONTFTPServer(ONTFTPServerInput{Enabled: true, Username: "ftpuser", Port: 21, RootDir: "/etc/passwd"})
	require.ErrorContains(t, err, "/mnt/")

	weak := "123"
	_, err = SaveONTSFTPClient(ONTSFTPClientInput{Username: "alice", Password: &weak, RootDir: "/mnt/usb1", Permission: "read_only"})
	require.ErrorContains(t, err, "8–256 characters")

	_, err = SaveONTLANPublicIP(ONTLANPublicIPInput{Enabled: true, IPAddress: "198.51.100.1", SubnetMask: "1.2.3.4"})
	require.ErrorContains(t, err, "subnet mask")

	badRSSI := -40
	_, err = ApplyONTEasyMesh(ONTEasyMeshInput{RSSIThreshold2G: &badRSSI})
	require.ErrorContains(t, err, "-100 and -55")

	_, err = SaveONTDDNS(ONTDDNSInput{WANDomain: "InternetGatewayDevice.WANDevice.1.WANConnectionDevice.1.WANPPPConnection.1", Provider: "unknown", HostName: "a.b"})
	require.ErrorContains(t, err, "unsupported DDNS service provider")

	_, err = RefreshONTSection("reboot")
	require.ErrorContains(t, err, "unknown ONT section")
}

func TestONTActionsMockDeviceFlowsAndPersistence(t *testing.T) {
	initONTTestDatabase(t)
	prev := opticalMonitor
	t.Cleanup(func() { opticalMonitor = prev })

	var mu sync.Mutex
	requests := []string{}
	lastMirrorForm := ""
	lastSFTPClientForm := ""
	lastAlias := ""
	ledMode := "0"
	collectDone := false
	dosLevel := "HIGH"
	const tok = "0123456789abcdef0123456789abcdef"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		mu.Unlock()
		_ = r.ParseForm()
		switch r.URL.Path {
		case "/index.asp":
			fmt.Fprint(w, `<iframe id="menuIframe"></iframe>`)
		case "/html/ssmp/collect/collectInfo.asp":
			fmt.Fprintf(w, `<input id="hwonttoken" value="%s">`, tok)
		case "/html/ssmp/common/getCollectStatus.asp":
			if collectDone {
				fmt.Fprint(w, "2")
			} else {
				fmt.Fprint(w, "1")
			}
		case "/html/ssmp/common/getCollectProgress.asp":
			if collectDone {
				fmt.Fprint(w, "100")
			} else {
				fmt.Fprint(w, "45")
			}
		case "/html/ssmp/collect/collectFaultInfo.cgi":
			assert.Equal(t, tok, r.Form.Get("x.X_HW_Token"))
			collectDone = true
			fmt.Fprint(w, `var ErrCode = "0";`)
		case "/html/ssmp/collect/colleInfodown.cgi":
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", `attachment; filename="fault-info.tar.gz"`)
			_, _ = w.Write([]byte("ARCHIVE-DATA"))
		case "/html/ssmp/mirrorportcfg/mirrorportconfig.asp":
			fmt.Fprintf(w, `<input name="onttoken" value="%s"><script>function TopoInfo(domain,EthNum){this.EthNum=EthNum;} var a=[new TopoInfo('dom','4')];</script>`, tok)
		case "/html/ssmp/mirrorportcfg/getmirrorport.cgi":
			fmt.Fprint(w, `\x7b\x22src1\x22:1,\x22src2\x22:0,\x22dest\x22:2,\x22type\x22:2,\x22time\x22:15,\x22expr\x22:15\x7d`)
		case "/html/ssmp/mirrorportcfg/setmirrorport.cgi":
			lastMirrorForm = r.PostForm.Encode()
			fmt.Fprint(w, `{"ErrCode":"0"}`)
		case "/html/ssmp/ledcfg/ledcfg.asp":
			fmt.Fprintf(w, `<input id="hwonttoken" value="%s"><script>var EnableLedSwitch = '%s';</script>`, tok, ledMode)
		case "/html/ssmp/ledcfg/set.cgi":
			assert.Equal(t, tok, r.Form.Get("x.X_HW_Token"))
			ledMode = r.Form.Get("x.X_HW_LedSwitch")
			fmt.Fprint(w, `{"Result":0}`)
		case "/html/ssmp/usbftp/usbhost.asp":
			fmt.Fprintf(w, `<input id="hwonttoken" value="%s"><script>function stSftpClientInfo(Domain,SftpEnable,Username,SftpRoorDir,Permission){this.Domain=Domain;this.SftpEnable=SftpEnable;this.Username=Username;this.SftpRoorDir=SftpRoorDir;this.Permission=Permission;} var c=[new stSftpClientInfo('InternetGatewayDevice.X_HW_SFTP.X_HW_SFTP_ClientInfo.1','1','ro','/mnt/usb1','1')];</script>`, tok)
		case "/html/ssmp/usbftp/add.cgi":
			lastSFTPClientForm = r.PostForm.Encode()
			fmt.Fprint(w, `{"Result":0}`)
		case "/html/bbsp/Dos/Dos.asp":
			fmt.Fprintf(w, `<input id="hwonttoken" value="%s"><script>var FltsecLevel = '%s';</script>`, tok, dosLevel)
		case "/html/ssmp/deviceinfo/deviceinfo.asp":
			fmt.Fprintf(w, `<input id="hwonttoken" value="%s"><script>function stDeviceInfo(ModelName,DeviceAlias){this.ModelName=ModelName;this.DeviceAlias=DeviceAlias;} var d=[new stDeviceInfo('HG8145V5','%s')];</script>`, tok, lastAlias)
		case "/html/ssmp/deviceinfo/set.cgi":
			lastAlias = r.Form.Get("x.X_HW_DeviceAlias")
			fmt.Fprint(w, `var ErrCode = "0";`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cfg := ontStoredConfig{ONTConfig: ONTConfig{Address: srv.URL, Username: "admin", Enabled: true, IntervalSeconds: 300}, Password: "secret"}
	c := newONTClient(cfg)
	c.authenticated = true
	opticalMonitor = &ontMonitor{loaded: true, config: cfg, client: c, view: ONTOverview{Config: cfg.ONTConfig}}

	collectSt, err := TriggerONTCollect()
	require.NoError(t, err)
	assert.Equal(t, "ready", collectSt.State)
	assert.True(t, collectSt.DownloadReady)

	var downloaded []byte
	err = DownloadONTCollectArchive(context.Background(), func(ct, fn string, r io.Reader) error {
		assert.Equal(t, "application/octet-stream", ct)
		assert.Equal(t, "fault-info.tar.gz", fn)
		var rErr error
		downloaded, rErr = io.ReadAll(r)
		return rErr
	})
	require.NoError(t, err)
	assert.Equal(t, "ARCHIVE-DATA", string(downloaded))

	mirrorSt, err := ApplyONTMirrorPort(ONTMirrorPortInput{Enable: true, Src1: 1, Dest: 2, Type: 2, TimeMinutes: 15})
	require.NoError(t, err)
	assert.True(t, mirrorSt.Active)
	assert.Contains(t, lastMirrorForm, "MirrorPortSet=1+0+2+2+15")

	ledSt, err := ApplyONTLEDMode(ONTLEDModeInput{Mode: "ForbidDelay"})
	require.NoError(t, err)
	assert.Equal(t, "ForbidDelay", ledSt.Mode)

	pwd := "StrongPass1!"
	usbSt, err := SaveONTSFTPClient(ONTSFTPClientInput{Enabled: true, Username: "ro", Password: &pwd, RootDir: "/mnt/usb1", Permission: "read_only"})
	require.NoError(t, err)
	assert.Contains(t, lastSFTPClientForm, "x.Permission=1")
	require.Len(t, usbSt.SFTPClients, 1)
	assert.Equal(t, "read_only", usbSt.SFTPClients[0].Permission)

	_, err = ApplyONTDoS(ONTDoSInput{SynFlood: true})
	require.ErrorContains(t, err, "not Custom")

	devSt, err := UpdateONTDeviceAlias("HomeGateway")
	require.NoError(t, err)
	assert.Equal(t, "HomeGateway", devSt.DeviceAlias)

	require.NotNil(t, opticalMonitor.view.Features)
	assert.Equal(t, "HomeGateway", opticalMonitor.view.Features.Device.DeviceAlias)
	assert.NotEmpty(t, requests)
}

func TestONTFirmwareErrorResponsesAreDetected(t *testing.T) {
	require.NoError(t, checkHuaweiCGIResponse(`var ErrCode = "0";`, http.StatusOK))
	err := checkHuaweiCGIResponse(`var ErrCode = "s0x001";`, http.StatusOK)
	require.ErrorContains(t, err, "s0x001")

	require.NoError(t, checkHuaweiAJAXResponse(`{"Result":0}`, http.StatusOK))
	err = checkHuaweiAJAXResponse(`{"result":-1,"error":"0xf720001"}`, http.StatusOK)
	require.ErrorContains(t, err, "0xf720001")
	err = checkHuaweiAJAXResponse(`{"Result":-1}`, http.StatusOK)
	require.ErrorContains(t, err, "code -1")
}

func TestONTLANStatsAndIncorrectStatsExtractFromFirmwareScript(t *testing.T) {
	html := `<script>
function LANStats(domain,txPackets,txPackets_H,txGoodBytes,txGoodBytes_H,txBadBytes,txBadBytes_H,rxPackets,rxPackets_H,rxGoodBytes,rxGoodBytes_H,rxBadBytes,rxBadBytes_H){
	this.domain = domain;
	this.txPackets = parseInt(txPackets_H)*4294967296 + parseInt(txPackets);
}
function IncorrectStats(domain,RcvFrame_Undersize,RcvTooLong,RcvFragmentFrame,RcvJabbersFrame,RcvFcsErrFrame,RcvAlignErrFrame,MacRxErrFrame,CarrierSenseErrCnt,ExcessCollisionFrame,MacSendErrFrame){
	this.domain = domain;
}
function GEInfo(domain,Mode,Speed,Status){
	this.domain=domain;this.Mode=Mode;this.Speed=Speed;this.Status=Status;
}
var userEthInfos = new Array(new LANStats("InternetGatewayDevice.X_HW_DEBUG.AMP.LANPort.2.Statistics","200","1","1024","2","0","0","100","0","2048","0","512","0"),null);
var badInfos = new Array(new IncorrectStats("InternetGatewayDevice.X_HW_DEBUG.AMP.LANPort.2.Statistics","1","0","0","0","2","0","0","0","1","0"),null);
var geInfos = new Array(new GEInfo("InternetGatewayDevice.X_HW_DEBUG.AMP.LANPort.2.CommonConfig","1","2","1"),null);
</script>`
	recs := extractONTRecords(html, "")
	eth := parseEthernetFeature(ontCollectedSource{Path: ontPageEth, Status: http.StatusOK, Records: recs})
	require.NotNil(t, eth)
	require.Len(t, eth.Ports, 1)
	p := eth.Ports[0]
	assert.True(t, p.LinkUp)
	assert.Equal(t, "1000 Mbps", p.SpeedLabel)
	assert.Equal(t, uint64((1<<32)+200), p.TXPackets)
	assert.Equal(t, uint64((2<<32)+1024), p.TXBytes)
	assert.Equal(t, uint64(2560), p.RXBytes)
	assert.Equal(t, uint64(3), p.RXErrors)
	assert.Equal(t, uint64(1), p.TXDrops)
}
