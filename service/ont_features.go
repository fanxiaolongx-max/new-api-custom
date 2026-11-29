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
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
)

const (
	ontPageOptic        = "/html/amp/opticinfo/opticinfo.asp"
	ontPageEth          = "/html/amp/ethinfo/ethinfo.asp"
	ontPageDevice       = "/html/ssmp/deviceinfo/deviceinfo.asp"
	ontPageCollect      = "/html/ssmp/collect/collectInfo.asp"
	ontPageMirrorPort   = "/html/ssmp/mirrorportcfg/mirrorportconfig.asp"
	ontPageRemoteMirror = "/html/bbsp/remotepktmirror/remotepktmirror.asp"
	ontPageLED          = "/html/ssmp/ledcfg/ledcfg.asp"
	ontPageUSBHost      = "/html/ssmp/usbftp/usbhost.asp"
	ontPageDLNA         = "/html/ssmp/dlna/dlna.asp"
	ontPageLANPublicIP  = "/html/bbsp/lanpublicip/lanpublicip.asp"
	ontPageEasyMesh     = "/html/amp/wlaninfo/easymeshTopo.asp"
	ontPageDDNS         = "/html/bbsp/ddns/ddns_tedata.asp"
	ontPageUPnP         = "/html/bbsp/upnp/upnp.asp"
	ontPageDoS          = "/html/bbsp/Dos/Dos.asp"
)

type ONTFeatures struct {
	CollectedAt int64 `json:"collected_at,omitempty"`

	Optic   *ONTOpticSummary  `json:"optic,omitempty"`
	Ethernet *ONTEthernetSummary `json:"ethernet,omitempty"`
	Device  *ONTDeviceSummary `json:"device,omitempty"`
	Collect *ONTCollectStatus `json:"collect,omitempty"`

	MirrorPort   *ONTMirrorPortState   `json:"mirror_port,omitempty"`
	RemoteMirror *ONTRemoteMirrorState `json:"remote_mirror,omitempty"`
	LED          *ONTLEDState          `json:"led,omitempty"`
	USB          *ONTUSBStorageState   `json:"usb,omitempty"`
	DLNA         *ONTDLNAState         `json:"dlna,omitempty"`
	LANPublicIP  *ONTLANPublicIPState  `json:"lan_public_ip,omitempty"`
	EasyMesh     *ONTEasyMeshState     `json:"easymesh,omitempty"`

	DDNS *ONTDDNSState `json:"ddns,omitempty"`
	UPnP *ONTUPnPState `json:"upnp,omitempty"`
	DoS  *ONTDoSState  `json:"dos,omitempty"`
}

type ONTOpticSummary struct {
	Available              bool   `json:"available"`
	LinkStatus             string `json:"link_status"`
	LosStatus              string `json:"los_status"`
	TransOpticPower        string `json:"trans_optic_power"`
	RevOpticPower          string `json:"rev_optic_power"`
	VoltageMV              string `json:"voltage_mv"`
	TemperatureC           string `json:"temperature_c"`
	BiasCurrentMA          string `json:"bias_current_ma"`
	VendorName             string `json:"vendor_name"`
	VendorSN               string `json:"vendor_sn"`
	DateCode               string `json:"date_code"`
	TxWaveLengthNM         string `json:"tx_wavelength_nm"`
	RxWaveLengthNM         string `json:"rx_wavelength_nm"`
	MaxTxDistanceKM        string `json:"max_tx_distance_km"`
	OltBudgetClass         string `json:"olt_budget_class,omitempty"`
	OltTxPower             string `json:"olt_tx_power,omitempty"`
	OltPONIdentifier       string `json:"olt_pon_identifier,omitempty"`
	BytesSent              string `json:"bytes_sent,omitempty"`
	BytesReceived          string `json:"bytes_received,omitempty"`
	PacketsSent            string `json:"packets_sent,omitempty"`
	PacketsReceived        string `json:"packets_received,omitempty"`
	ErrorsSent             string `json:"errors_sent,omitempty"`
	ErrorsReceived         string `json:"errors_received,omitempty"`
	DiscardPacketsReceived string `json:"discard_packets_received,omitempty"`
}

type ONTEthernetPort struct {
	Index      int    `json:"index"`
	Name       string `json:"name"`
	Domain     string `json:"domain"`
	LinkUp     bool   `json:"link_up"`
	Duplex     string `json:"duplex"`
	SpeedMbps  int    `json:"speed_mbps"`
	SpeedLabel string `json:"speed_label"`
	TXBytes    uint64 `json:"tx_bytes"`
	RXBytes    uint64 `json:"rx_bytes"`
	TXPackets  uint64 `json:"tx_packets"`
	RXPackets  uint64 `json:"rx_packets"`
	RXErrors   uint64 `json:"rx_errors"`
	TXErrors   uint64 `json:"tx_errors"`
	RXDrops    uint64 `json:"rx_drops"`
	TXDrops    uint64 `json:"tx_drops"`
}

type ONTEthernetSummary struct {
	Available  bool              `json:"available"`
	LanMAC     string            `json:"lan_mac"`
	WLanMAC    string            `json:"wlan_mac"`
	MainUpPort string            `json:"main_up_port"`
	UpPortMode string            `json:"up_port_mode"`
	Ports      []ONTEthernetPort `json:"ports"`
}

type ONTDeviceSummary struct {
	Available       bool   `json:"available"`
	ModelName       string `json:"model_name"`
	VendorID        string `json:"vendor_id"`
	Description     string `json:"description"`
	SerialNumber    string `json:"serial_number"`
	HardwareVersion string `json:"hardware_version"`
	SoftwareVersion string `json:"software_version"`
	ReleaseTime     string `json:"release_time"`
	ManufactureInfo string `json:"manufacture_info"`
	DeviceAlias     string `json:"device_alias"`
	MAC             string `json:"mac"`
	ONTID           string `json:"ont_id"`
	ONTStatus       string `json:"ont_status"`
	VoiceLineStatus string `json:"voice_line_status,omitempty"`
	VoicePhyStatus  string `json:"voice_phy_status,omitempty"`
}

type ONTCollectStatus struct {
	Available     bool   `json:"available"`
	StatusCode    string `json:"status_code"`
	State         string `json:"state"`
	Percentage    int    `json:"percentage"`
	DownloadReady bool   `json:"download_ready"`
}

type ONTMirrorPortState struct {
	Available        bool   `json:"available"`
	Active           bool   `json:"active"`
	EthPortNum       int    `json:"eth_port_num"`
	PonPortValue     int    `json:"pon_port_value"`
	PonMode          string `json:"pon_mode"`
	Src1             int    `json:"src1"`
	Src2             int    `json:"src2"`
	Dest             int    `json:"dest"`
	Type             int    `json:"type"`
	TimeMinutes      int    `json:"time_minutes"`
	RemainingMinutes int    `json:"remaining_minutes"`
}

type ONTRemoteMirrorInterface struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Kind  string `json:"kind"`
}

type ONTRemoteMirrorState struct {
	Available                bool                       `json:"available"`
	RemoteMirrorSupported    bool                       `json:"remote_mirror_supported"`
	MirrorActive             bool                       `json:"mirror_active"`
	SourceIP                 string                     `json:"source_ip"`
	DestIP                   string                     `json:"dest_ip"`
	Direction                string                     `json:"direction"`
	Interface                string                     `json:"interface"`
	Interfaces               []ONTRemoteMirrorInterface `json:"interfaces"`
	ChunkedSupported         bool                       `json:"chunked_supported"`
	ChunkedDownloadSupported bool                       `json:"chunked_download_supported"`
	ChunkedError             string                     `json:"chunked_error,omitempty"`
	ChunkedActive            bool                       `json:"chunked_active"`
	ChunkedMode              string                     `json:"chunked_mode"`
	ChunkedMaxMinutes        int                        `json:"chunked_max_minutes"`
	ChunkedElapsedMin        int                        `json:"chunked_elapsed_min"`
	ChunkedBytes             uint64                     `json:"chunked_bytes"`
}

type ONTLEDOffSchedule struct {
	Domain    string `json:"domain"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type ONTLEDState struct {
	Available    bool                `json:"available"`
	Mode         string              `json:"mode"`
	SwitchValue  int                 `json:"switch_value"`
	MaxSchedules int                 `json:"max_schedules"`
	Schedules    []ONTLEDOffSchedule `json:"schedules"`
}

type ONTFTPServerConfig struct {
	Domain   string `json:"domain"`
	Enabled  bool   `json:"enabled"`
	Username string `json:"username"`
	Port     int    `json:"port"`
	RootDir  string `json:"root_dir"`
}

type ONTSFTPServerConfig struct {
	Domain         string `json:"domain"`
	Enabled        bool   `json:"enabled"`
	Port           int    `json:"port"`
	LANEnable      bool   `json:"lan_enable"`
	WANEnable      bool   `json:"wan_enable"`
	Status         string `json:"status"`
	MaxIdleSec     int    `json:"max_idle_sec"`
	MaxDurationSec int    `json:"max_duration_sec"`
	OnlineSec      int    `json:"online_sec"`
}

type ONTSFTPClientConfig struct {
	Domain     string `json:"domain"`
	Enabled    bool   `json:"enabled"`
	Username   string `json:"username"`
	RootDir    string `json:"root_dir"`
	Permission string `json:"permission"`
}

type ONTFTPDownloadTask struct {
	Domain    string `json:"domain"`
	Username  string `json:"username"`
	URL       string `json:"url"`
	Port      string `json:"port"`
	LocalPath string `json:"local_path"`
	Status    string `json:"status"`
	Device    string `json:"device"`
}

type ONTUSBStorageState struct {
	Available      bool                  `json:"available"`
	SambaSupported bool                  `json:"samba_supported"`
	Devices        []string              `json:"devices"`
	LanIPs         []string              `json:"lan_ips"`
	FTP            ONTFTPServerConfig    `json:"ftp"`
	SFTP           ONTSFTPServerConfig   `json:"sftp"`
	SFTPClients    []ONTSFTPClientConfig `json:"sftp_clients"`
	Downloads      []ONTFTPDownloadTask  `json:"downloads"`
}

type ONTDLNADirectory struct {
	Domain  string `json:"domain"`
	Active  bool   `json:"active"`
	Path    string `json:"path"`
	PathUTF string `json:"path_utf"`
}

type ONTDLNAState struct {
	Available    bool               `json:"available"`
	Enabled      bool               `json:"enabled"`
	ShareAllPath bool               `json:"share_all_path"`
	MaxDirs      int                `json:"max_dirs"`
	Directories  []ONTDLNADirectory `json:"directories"`
}

type ONTLANPublicIPItem struct {
	Domain     string `json:"domain"`
	Enabled    bool   `json:"enabled"`
	IPAddress  string `json:"ip_address"`
	SubnetMask string `json:"subnet_mask"`
}

type ONTLANPublicIPState struct {
	Available    bool                 `json:"available"`
	MaxInstances int                  `json:"max_instances"`
	Instances    []ONTLANPublicIPItem `json:"instances"`
}

type ONTEasyMeshStation struct {
	MAC  string `json:"mac"`
	Link string `json:"link"`
}

type ONTEasyMeshNode struct {
	MAC      string               `json:"mac"`
	Link     string               `json:"link,omitempty"`
	Role     string               `json:"role"`
	Children []ONTEasyMeshNode    `json:"children,omitempty"`
	Stations []ONTEasyMeshStation `json:"stations,omitempty"`
}

type ONTEasyMeshState struct {
	Available        bool             `json:"available"`
	Enabled          bool             `json:"enabled"`
	FitAPDisabled    bool             `json:"fit_ap_disabled"`
	RSSIThreshold2G  *int             `json:"rssi_threshold_2g,omitempty"`
	RSSIThreshold5G  *int             `json:"rssi_threshold_5g,omitempty"`
	Topology         *ONTEasyMeshNode `json:"topology,omitempty"`
}

type ONTDDNSWANOption struct {
	Domain      string `json:"domain"`
	Name        string `json:"name"`
	ServiceList string `json:"service_list"`
}

type ONTDDNSRule struct {
	Domain         string `json:"domain"`
	WANDomain      string `json:"wan_domain"`
	WANName        string `json:"wan_name"`
	Enabled        bool   `json:"enabled"`
	Provider       string `json:"provider"`
	Username       string `json:"username"`
	Port           int    `json:"port"`
	DomainName     string `json:"domain_name"`
	HostName       string `json:"host_name"`
	SaltAddress    string `json:"salt_address,omitempty"`
	Status         string `json:"status"`
	LastError      string `json:"last_error"`
	LastUpdateTime string `json:"last_update_time"`
}

type ONTDDNSState struct {
	Available          bool               `json:"available"`
	SupportedProviders []string           `json:"supported_providers"`
	WANOptions         []ONTDDNSWANOption `json:"wan_options"`
	Rules              []ONTDDNSRule      `json:"rules"`
}

type ONTUPnPMapping struct {
	Enabled       bool   `json:"enabled"`
	LeaseDuration uint64 `json:"lease_duration"`
	RemoteHost    string `json:"remote_host"`
	ExternalPort  string `json:"external_port"`
	InternalPort  string `json:"internal_port"`
	Protocol      string `json:"protocol"`
	InternalClient string `json:"internal_client"`
	Description   string `json:"description"`
}

type ONTUPnPState struct {
	Available    bool             `json:"available"`
	Enabled      bool             `json:"enabled"`
	SlaveEnabled bool             `json:"slave_enabled"`
	PortMappings []ONTUPnPMapping `json:"port_mappings"`
}

type ONTDoSState struct {
	Available         bool   `json:"available"`
	Editable          bool   `json:"editable"`
	FirewallLevel     string `json:"firewall_level"`
	SynFlood          bool   `json:"syn_flood"`
	IcmpEchoReply     bool   `json:"icmp_echo_reply"`
	IcmpRedirect      bool   `json:"icmp_redirect"`
	Land              bool   `json:"land"`
	Smurf             bool   `json:"smurf"`
	Winnuke           bool   `json:"winnuke"`
	PingSweep         bool   `json:"ping_sweep"`
	PortScanSupported bool   `json:"port_scan_supported"`
	PortScan          bool   `json:"port_scan"`
	FragmentFlood     bool   `json:"fragment_flood"`
}

var (
	ontJSVarRegex         = regexp.MustCompile(`\bvar\s+([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(?:'((?:\\.|[^'\\])*)'|"((?:\\.|[^"\\])*)")`)
	ontJSRawVarRegex      = regexp.MustCompile(`\bvar\s+([A-Za-z_][A-Za-z0-9_]*)\s*=\s*([^;\r\n]+)\s*;`)
	ontHexEscapeRegex     = regexp.MustCompile(`\\x([0-9a-fA-F]{2})`)
	ontDomainLANPortRegex = regexp.MustCompile(`LANPort\.(\d+)\.`)
)

type ontCollectedSource struct {
	Path        string
	Status      int
	Body        string
	ExtraBodies map[string]string
	Records     []ONTRecord
}

func decodeHWHexString(raw string) string {
	return ontHexEscapeRegex.ReplaceAllStringFunc(raw, func(token string) string {
		val, err := strconv.ParseUint(token[2:], 16, 8)
		if err != nil {
			return token
		}
		return string([]byte{byte(val)})
	})
}

func extractONTJSStringVar(js, name string) string {
	for _, m := range ontJSVarRegex.FindAllStringSubmatch(js, 256) {
		if m[1] == name {
			if m[2] != "" {
				return decodeHWHexString(m[2])
			}
			return decodeHWHexString(m[3])
		}
	}
	return ""
}

func extractONTJSRawVar(js, name string) string {
	for _, m := range ontJSRawVarRegex.FindAllStringSubmatch(js, 256) {
		if m[1] == name {
			return strings.TrimSpace(m[2])
		}
	}
	return ""
}

func uint32StrToIPv4(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if ip := net.ParseIP(raw); ip != nil {
		return ip.String()
	}
	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return raw
	}
	if v == 0 || v == 0xffffffff {
		return ""
	}
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], uint32(v))
	return net.IP(b[:]).String()
}

func formatONTMacDigits(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.Contains(raw, ":") || len(raw) != 12 {
		return strings.ToUpper(raw)
	}
	parts := make([]string, 6)
	for i := 0; i < 6; i++ {
		parts[i] = strings.ToUpper(raw[i*2 : i*2+2])
	}
	return strings.Join(parts, ":")
}

func parseONTUint64Pair(lowStr, highStr string) uint64 {
	low, _ := strconv.ParseUint(strings.TrimSpace(lowStr), 10, 64)
	high, _ := strconv.ParseUint(strings.TrimSpace(highStr), 10, 64)
	return high*(1<<32) + low
}

func mapONTEthSpeed(code string) (int, string) {
	switch strings.TrimSpace(code) {
	case "0", "10", "Auto_10":
		return 10, "10 Mbps"
	case "1", "100", "Auto_100":
		return 100, "100 Mbps"
	case "2", "1000", "Auto_1000":
		return 1000, "1000 Mbps"
	case "3":
		return 2500, "2.5 Gbps"
	case "6":
		return 5000, "5 Gbps"
	case "4", "10000", "Auto_10000":
		return 10000, "10 Gbps"
	default:
		return 0, "--"
	}
}

func mapONTEthDuplex(code string) string {
	switch strings.TrimSpace(code) {
	case "0", "Half", "Auto_Half":
		return "half"
	case "1", "Full", "Auto_Full":
		return "full"
	default:
		return ""
	}
}

func parseOpticFeature(src ontCollectedSource) *ONTOpticSummary {
	if src.Status != http.StatusOK {
		return nil
	}
	s := &ONTOpticSummary{Available: true}
	for _, rec := range src.Records {
		switch strings.ToLower(rec.Name) {
		case "stopticinfo":
			s.LinkStatus = strings.TrimSpace(rec.Fields["LinkStatus"])
			s.LosStatus = strings.TrimSpace(rec.Fields["LosStatus"])
			s.TransOpticPower = strings.TrimSpace(rec.Fields["transOpticPower"])
			s.RevOpticPower = strings.TrimSpace(rec.Fields["revOpticPower"])
			s.VoltageMV = strings.TrimSpace(rec.Fields["voltage"])
			s.TemperatureC = strings.TrimSpace(rec.Fields["temperature"])
			s.BiasCurrentMA = strings.TrimSpace(rec.Fields["bias"])
			s.VendorName = strings.TrimSpace(rec.Fields["VendorName"])
			s.VendorSN = strings.TrimSpace(rec.Fields["VendorSN"])
			s.DateCode = strings.TrimSpace(rec.Fields["DateCode"])
			s.TxWaveLengthNM = strings.TrimSpace(rec.Fields["TxWaveLength"])
			s.RxWaveLengthNM = strings.TrimSpace(rec.Fields["RxWaveLength"])
			s.MaxTxDistanceKM = strings.TrimSpace(rec.Fields["MaxTxDistance"])
		case "stoltopticinfo":
			s.OltBudgetClass = strings.TrimSpace(rec.Fields["BudgetClass"])
			s.OltTxPower = strings.TrimSpace(rec.Fields["TxPower"])
			s.OltPONIdentifier = strings.TrimSpace(rec.Fields["PONIdentifier"])
		case "ststats":
			s.BytesSent = strings.TrimSpace(rec.Fields["BytesSent"])
			s.BytesReceived = strings.TrimSpace(rec.Fields["BytesReceived"])
			s.PacketsSent = strings.TrimSpace(rec.Fields["PacketsSent"])
			s.PacketsReceived = strings.TrimSpace(rec.Fields["PacketsReceived"])
			s.ErrorsSent = strings.TrimSpace(rec.Fields["ErrorsSent"])
			s.ErrorsReceived = strings.TrimSpace(rec.Fields["ErrorsReceived"])
			s.DiscardPacketsReceived = strings.TrimSpace(rec.Fields["DiscardPacketsReceived"])
		}
	}
	return s
}

func parseEthernetFeature(src ontCollectedSource) *ONTEthernetSummary {
	if src.Status != http.StatusOK {
		return nil
	}
	s := &ONTEthernetSummary{Available: true, Ports: []ONTEthernetPort{}}
	byIdx := map[int]*ONTEthernetPort{}
	ensurePort := func(idx int, domain string) *ONTEthernetPort {
		if p, ok := byIdx[idx]; ok {
			if p.Domain == "" {
				p.Domain = domain
			}
			return p
		}
		p := &ONTEthernetPort{Index: idx, Name: fmt.Sprintf("LAN %d", idx), Domain: domain, SpeedLabel: "--"}
		byIdx[idx] = p
		return p
	}
	for _, rec := range src.Records {
		switch strings.ToLower(rec.Name) {
		case "devicelanmac":
			s.LanMAC = rec.Fields["LanMac"]
			s.WLanMAC = rec.Fields["WLANMac"]
			if s.WLanMAC == "" {
				s.WLanMAC = rec.Fields["WLanMac"]
			}
		case "stconfigport":
			s.MainUpPort = rec.Fields["X_HW_MainUpPort"]
			s.UpPortMode = rec.Fields["typpon"]
		case "geinfo":
			domain := rec.Fields["domain"]
			if m := ontDomainLANPortRegex.FindStringSubmatch(domain); m != nil {
				idx, _ := strconv.Atoi(m[1])
				if idx > 0 {
					p := ensurePort(idx, domain)
					linkUp := rec.Fields["Status"] == "1" || strings.EqualFold(rec.Fields["Status"], "up")
					p.LinkUp = linkUp
					if linkUp {
						p.Duplex = mapONTEthDuplex(rec.Fields["Mode"])
						p.SpeedMbps, p.SpeedLabel = mapONTEthSpeed(rec.Fields["Speed"])
					} else {
						p.Duplex = ""
						p.SpeedMbps, p.SpeedLabel = 0, "--"
					}
				}
			}
		case "lanstats":
			domain := rec.Fields["domain"]
			if m := ontDomainLANPortRegex.FindStringSubmatch(domain); m != nil {
				idx, _ := strconv.Atoi(m[1])
				if idx > 0 {
					p := ensurePort(idx, domain)
					p.TXPackets = parseONTUint64Pair(rec.Fields["txPackets"], rec.Fields["txPackets_H"])
					p.RXPackets = parseONTUint64Pair(rec.Fields["rxPackets"], rec.Fields["rxPackets_H"])
					p.TXBytes = parseONTUint64Pair(rec.Fields["txGoodBytes"], rec.Fields["txGoodBytes_H"]) +
						parseONTUint64Pair(rec.Fields["txBadBytes"], rec.Fields["txBadBytes_H"])
					p.RXBytes = parseONTUint64Pair(rec.Fields["rxGoodBytes"], rec.Fields["rxGoodBytes_H"]) +
						parseONTUint64Pair(rec.Fields["rxBadBytes"], rec.Fields["rxBadBytes_H"])
				}
			}
		case "incorrectstats":
			domain := rec.Fields["domain"]
			if m := ontDomainLANPortRegex.FindStringSubmatch(domain); m != nil {
				idx, _ := strconv.Atoi(m[1])
				if idx > 0 {
					p := ensurePort(idx, domain)
					under, _ := strconv.ParseUint(rec.Fields["RcvFrame_Undersize"], 10, 64)
					tooLong, _ := strconv.ParseUint(rec.Fields["RcvTooLong"], 10, 64)
					jabber, _ := strconv.ParseUint(rec.Fields["RcvJabbersFrame"], 10, 64)
					fcs, _ := strconv.ParseUint(rec.Fields["RcvFcsErrFrame"], 10, 64)
					align, _ := strconv.ParseUint(rec.Fields["RcvAlignErrFrame"], 10, 64)
					macRx, _ := strconv.ParseUint(rec.Fields["MacRxErrFrame"], 10, 64)
					carrier, _ := strconv.ParseUint(rec.Fields["CarrierSenseErrCnt"], 10, 64)
					excess, _ := strconv.ParseUint(rec.Fields["ExcessCollisionFrame"], 10, 64)
					macTx, _ := strconv.ParseUint(rec.Fields["MacSendErrFrame"], 10, 64)
					delta := tooLong + fcs
					if tooLong >= jabber && fcs >= jabber && delta >= jabber {
						delta -= jabber
					}
					p.RXErrors = under + macRx + delta
					p.RXDrops = under + align + macRx + delta
					p.TXDrops = carrier + excess + macTx
				}
			}
		}
	}
	indices := make([]int, 0, len(byIdx))
	for k := range byIdx {
		indices = append(indices, k)
	}
	sort.Ints(indices)
	for _, idx := range indices {
		s.Ports = append(s.Ports, *byIdx[idx])
	}
	return s
}

func parseDeviceFeature(src ontCollectedSource) *ONTDeviceSummary {
	if src.Status != http.StatusOK {
		return nil
	}
	s := &ONTDeviceSummary{Available: true}
	for _, rec := range src.Records {
		switch strings.ToLower(rec.Name) {
		case "stdeviceinfo", "gdgddeviceinfo", "aisapdeviceinfo":
			if v := rec.Fields["ModelName"]; v != "" {
				s.ModelName = v
			}
			if v := rec.Fields["VendorID"]; v != "" {
				s.VendorID = v
			}
			if v := rec.Fields["Description"]; v != "" {
				s.Description = v
			}
			if v := rec.Fields["SerialNumber"]; v != "" {
				s.SerialNumber = v
			}
			if v := rec.Fields["HardwareVersion"]; v != "" {
				s.HardwareVersion = v
			}
			if v := rec.Fields["SoftwareVersion"]; v != "" {
				s.SoftwareVersion = v
			}
			if v := rec.Fields["ReleaseTime"]; v != "" {
				s.ReleaseTime = v
			}
			if v := rec.Fields["ManufactureInfo"]; v != "" {
				s.ManufactureInfo = v
			}
			if v := rec.Fields["DeviceAlias"]; v != "" {
				s.DeviceAlias = v
			}
			if v := rec.Fields["Mac"]; v != "" {
				s.MAC = v
			}
		case "ontinfo":
			s.ONTID = rec.Fields["ONTID"]
			s.ONTStatus = rec.Fields["Status"]
		case "stline":
			s.VoiceLineStatus = rec.Fields["Status"]
		case "stphy":
			s.VoicePhyStatus = rec.Fields["X_HW_Status"]
		}
	}
	return s
}

func parseCollectFeature(src ontCollectedSource) *ONTCollectStatus {
	if src.Status != http.StatusOK {
		return nil
	}
	statusCode := strings.TrimSpace(src.ExtraBodies["status"])
	pctStr := strings.TrimSpace(src.ExtraBodies["progress"])
	pct, _ := strconv.Atoi(pctStr)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	state := "idle"
	ready := false
	switch statusCode {
	case "", "0":
		state = "idle"
	case "1":
		state = "collecting"
	default:
		state = "ready"
		ready = true
	}
	return &ONTCollectStatus{
		Available:     true,
		StatusCode:    statusCode,
		State:         state,
		Percentage:    pct,
		DownloadReady: ready,
	}
}

func parseMirrorPortFeature(src ontCollectedSource) *ONTMirrorPortState {
	if src.Status != http.StatusOK {
		return nil
	}
	s := &ONTMirrorPortState{
		Available:    true,
		EthPortNum:   4,
		PonPortValue: 10,
		PonMode:      extractONTJSStringVar(src.Body, "ontPonMode"),
	}
	for _, rec := range src.Records {
		if strings.EqualFold(rec.Name, "TopoInfo") {
			if n, err := strconv.Atoi(strings.TrimSpace(rec.Fields["EthNum"])); err == nil && n > 0 && n <= 8 {
				s.EthPortNum = n
			}
		}
	}
	raw := strings.TrimSpace(decodeHWHexString(src.ExtraBodies["getmirrorport"]))
	if raw != "" {
		var parsed struct {
			Src1 int `json:"src1"`
			Src2 int `json:"src2"`
			Dest int `json:"dest"`
			Type int `json:"type"`
			Time int `json:"time"`
			Expr int `json:"expr"`
		}
		if err := common.UnmarshalJsonStr(raw, &parsed); err == nil {
			s.Src1 = parsed.Src1
			s.Src2 = parsed.Src2
			s.Dest = parsed.Dest
			s.Type = parsed.Type
			s.TimeMinutes = parsed.Time
			s.RemainingMinutes = parsed.Expr
			s.Active = parsed.Src1 != 0 || parsed.Src2 != 0
		}
	}
	return s
}

func parseRemoteMirrorFeature(src ontCollectedSource) *ONTRemoteMirrorState {
	if src.Status != http.StatusOK {
		return nil
	}
	cfgMode := strings.ToUpper(extractONTJSStringVar(src.Body, "CfgMode"))
	remoteMirrorEnabled := extractONTJSStringVar(src.Body, "remoteMirrorEnable")
	changeFlag := extractONTJSStringVar(src.Body, "changeFlag")
	remoteMirrorSupported := !((cfgMode == "TTNET2" || cfgMode == "DINFOTEK2") &&
		(remoteMirrorEnabled == "0" || changeFlag == "0"))
	chunkedDownloadSupported := extractONTJSStringVar(src.Body, "CoreDumpdisplayFlag") == "1"
	s := &ONTRemoteMirrorState{
		Available:                true,
		RemoteMirrorSupported:    remoteMirrorSupported,
		MirrorActive:             extractONTJSStringVar(src.Body, "MirrorStart") == "1",
		Direction:                "ALL",
		Interface:                "ALL",
		Interfaces:               []ONTRemoteMirrorInterface{},
		ChunkedDownloadSupported: chunkedDownloadSupported,
		ChunkedMode:              "Internet",
		ChunkedMaxMinutes:        20,
	}
	mirrorMatches := 0
	for _, rec := range src.Records {
		switch strings.ToLower(rec.Name) {
		case "stclassificationarr":
			if rec.Fields["X_HW_Mirror"] == "1" {
				mirrorMatches++
				if ci := rec.Fields["ClassInterface"]; ci != "" {
					s.Interface = ci
				}
				if dir := rec.Fields["X_HW_Dircetion"]; dir != "" {
					s.Direction = dir
				}
			}
		case "geinfo":
			if rec.Fields["Status"] == "1" {
				dom := rec.Fields["domain"]
				if dom == "" {
					dom = rec.Fields["Domain"]
				}
				if m := ontDomainLANPortRegex.FindStringSubmatch(dom); m != nil {
					idx := m[1]
					s.Interfaces = append(s.Interfaces, ONTRemoteMirrorInterface{
						Label: "LAN " + idx,
						Value: "InternetGatewayDevice.LANDevice.1.LANEthernetInterfaceConfig." + idx,
						Kind:  "lan",
					})
				}
			}
		case "stwlanwifi":
			dom := rec.Fields["domain"]
			ssid := rec.Fields["ssid"]
			name := rec.Fields["name"]
			label := ssid
			if label == "" {
				label = name
			}
			if name != "" && ssid != "" {
				label = fmt.Sprintf("%s (%s)", ssid, name)
			}
			if dom != "" && label != "" {
				s.Interfaces = append(s.Interfaces, ONTRemoteMirrorInterface{
					Label: label,
					Value: dom,
					Kind:  "wlan",
				})
			}
		}
	}
	if mirrorMatches >= 2 || !s.MirrorActive {
		s.Direction = "ALL"
	}
	raw := strings.TrimSpace(decodeHWHexString(src.ExtraBodies["getchunkedcapt"]))
	if raw != "" {
		var parsed struct {
			Status     int    `json:"Status"`
			CaptMaxMin int    `json:"CaptMaxMin"`
			CaptedMin  int    `json:"CaptedMin"`
			BytesNum   uint64 `json:"BytesNum"`
			CaptType   int    `json:"CaptType"`
		}
		if err := common.UnmarshalJsonStr(raw, &parsed); err == nil {
			s.ChunkedSupported = true
			s.ChunkedActive = parsed.Status == 1
			if parsed.CaptMaxMin > 0 {
				s.ChunkedMaxMinutes = parsed.CaptMaxMin
			}
			s.ChunkedElapsedMin = parsed.CaptedMin
			s.ChunkedBytes = parsed.BytesNum
			switch parsed.CaptType {
			case 1:
				s.ChunkedMode = "Wireless"
			case 2:
				s.ChunkedMode = "Voice"
			default:
				s.ChunkedMode = "Internet"
			}
		}
	} else if st := src.ExtraBodies["getchunkedcapt_status"]; st != "" && st != "200" {
		s.ChunkedSupported = false
		if errCode := src.ExtraBodies["getchunkedcapt_err"]; errCode != "" {
			s.ChunkedError = errCode
		} else {
			s.ChunkedError = "HTTP " + st
		}
	}
	return s
}

func parseLEDFeature(src ontCollectedSource) *ONTLEDState {
	if src.Status != http.StatusOK {
		return nil
	}
	swStr := extractONTJSStringVar(src.Body, "EnableLedSwitch")
	swVal, err := strconv.Atoi(swStr)
	if err != nil {
		swVal = 0
	}
	mode := "Enable"
	if swVal == 1 {
		mode = "Forbid"
	} else if swVal == 2 {
		mode = "ForbidDelay"
	}
	s := &ONTLEDState{
		Available:    true,
		Mode:         mode,
		SwitchValue:  swVal,
		MaxSchedules: 4,
		Schedules:    []ONTLEDOffSchedule{},
	}
	for _, rec := range src.Records {
		if strings.EqualFold(rec.Name, "stLedOffTimeInfo") && rec.Fields["domain"] != "" {
			s.Schedules = append(s.Schedules, ONTLEDOffSchedule{
				Domain:    rec.Fields["domain"],
				StartTime: rec.Fields["StartTime"],
				EndTime:   rec.Fields["EndTime"],
			})
		}
	}
	return s
}

func parseUSBFeature(src ontCollectedSource) *ONTUSBStorageState {
	if src.Status != http.StatusOK {
		return nil
	}
	s := &ONTUSBStorageState{
		Available:      true,
		SambaSupported: false,
		Devices:        []string{},
		LanIPs:         []string{},
		FTP:            ONTFTPServerConfig{Port: 21},
		SFTP:           ONTSFTPServerConfig{Port: 22, MaxIdleSec: 300},
		SFTPClients:    []ONTSFTPClientConfig{},
		Downloads:      []ONTFTPDownloadTask{},
	}
	for _, rec := range src.Records {
		switch strings.ToLower(rec.Name) {
		case "stlanhostinfo":
			if ip := rec.Fields["ipaddr"]; ip != "" && rec.Fields["enable"] != "0" {
				s.LanIPs = append(s.LanIPs, ip)
			}
		case "stusbdevice":
			if list := strings.TrimSpace(rec.Fields["DeviceList"]); list != "" {
				for _, part := range strings.Split(list, "|") {
					part = strings.TrimSpace(part)
					if part != "" && part != "null" && part != "undefined" {
						s.Devices = append(s.Devices, part)
					}
				}
			}
		case "stftpsrvcfg":
			port, _ := strconv.Atoi(rec.Fields["ftpport"])
			s.FTP = ONTFTPServerConfig{
				Domain:   rec.Fields["domain"],
				Enabled:  rec.Fields["enable"] == "1" || strings.EqualFold(rec.Fields["enable"], "true"),
				Username: rec.Fields["username"],
				Port:     port,
				RootDir:  rec.Fields["rootdirpath"],
			}
		case "stsftpsrvcfg":
			port, _ := strconv.Atoi(rec.Fields["SftpPort"])
			idle, _ := strconv.Atoi(rec.Fields["SftpMaxIdleDur"])
			dur, _ := strconv.Atoi(rec.Fields["SftpMaxDuration"])
			online, _ := strconv.Atoi(rec.Fields["SftpEnableTime"])
			status := "DOWN"
			if rec.Fields["SftpStatus"] == "1" {
				status = "UP"
			}
			s.SFTP = ONTSFTPServerConfig{
				Domain:         rec.Fields["Domain"],
				Enabled:        rec.Fields["SftpEnable"] == "1",
				Port:           port,
				LANEnable:      rec.Fields["SftpLANEnable"] == "1",
				WANEnable:      rec.Fields["SftpWANEnable"] == "1",
				Status:         status,
				MaxIdleSec:     idle,
				MaxDurationSec: dur,
				OnlineSec:      online,
			}
		case "stsftpclientinfo":
			perm := "read_write"
			if rec.Fields["Permission"] == "1" {
				perm = "read_only"
			}
			s.SFTPClients = append(s.SFTPClients, ONTSFTPClientConfig{
				Domain:     rec.Fields["Domain"],
				Enabled:    rec.Fields["SftpEnable"] == "1",
				Username:   rec.Fields["SftpUserName"],
				RootDir:    rec.Fields["SftpRoorDir"],
				Permission: perm,
			})
		case "strecordlist":
			s.Downloads = append(s.Downloads, ONTFTPDownloadTask{
				Domain:    rec.Fields["domain"],
				Username:  rec.Fields["Username"],
				URL:       rec.Fields["URL"],
				Port:      rec.Fields["Port"],
				LocalPath: rec.Fields["LocalPath"],
				Status:    rec.Fields["Status"],
				Device:    rec.Fields["Device"],
			})
		}
	}
	return s
}

func parseDLNAFeature(src ontCollectedSource) *ONTDLNAState {
	if src.Status != http.StatusOK {
		return nil
	}
	s := &ONTDLNAState{
		Available:   true,
		MaxDirs:     10,
		Directories: []ONTDLNADirectory{},
	}
	for _, rec := range src.Records {
		switch strings.ToLower(rec.Name) {
		case "stdlnaservice":
			s.Enabled = rec.Fields["Enable"] == "1"
			s.ShareAllPath = rec.Fields["ShareAllPath"] == "1"
		case "stdlnadirectory":
			if rec.Fields["domain"] != "" {
				s.Directories = append(s.Directories, ONTDLNADirectory{
					Domain:  rec.Fields["domain"],
					Active:  rec.Fields["Active"] == "1",
					Path:    rec.Fields["ContentDirectory"],
					PathUTF: rec.Fields["ContentDirectoryUTF"],
				})
			}
		}
	}
	return s
}

func parseLANPublicIPFeature(src ontCollectedSource) *ONTLANPublicIPState {
	if src.Status != http.StatusOK {
		return nil
	}
	s := &ONTLANPublicIPState{
		Available:    true,
		MaxInstances: 2,
		Instances:    []ONTLANPublicIPItem{},
	}
	for _, rec := range src.Records {
		if strings.EqualFold(rec.Name, "stLanPublicIPClass") && rec.Fields["domain"] != "" {
			s.Instances = append(s.Instances, ONTLANPublicIPItem{
				Domain:     rec.Fields["domain"],
				Enabled:    rec.Fields["Enable"] == "1",
				IPAddress:  rec.Fields["IPAddress"],
				SubnetMask: rec.Fields["SubnetMask"],
			})
		}
	}
	return s
}

func convertEasyMeshNode(raw map[string]any, role string) ONTEasyMeshNode {
	node := ONTEasyMeshNode{Role: role}
	if macVal, ok := raw["mac_address"].(string); ok {
		node.MAC = formatONTMacDigits(macVal)
	}
	if linkVal, ok := raw["link"].(string); ok {
		node.Link = linkVal
	}
	if kids, ok := raw["child_devices"].([]any); ok {
		for _, item := range kids {
			if childMap, ok := item.(map[string]any); ok {
				node.Children = append(node.Children, convertEasyMeshNode(childMap, "Agent"))
			}
		}
	}
	if stas, ok := raw["station_info"].([]any); ok {
		for _, item := range stas {
			if staMap, ok := item.(map[string]any); ok {
				mac, _ := staMap["station_mac"].(string)
				link, _ := staMap["link"].(string)
				if mac != "" || link != "" {
					node.Stations = append(node.Stations, ONTEasyMeshStation{
						MAC:  formatONTMacDigits(mac),
						Link: link,
					})
				}
			}
		}
	}
	return node
}

func parseEasyMeshFeature(src ontCollectedSource) *ONTEasyMeshState {
	if src.Status != http.StatusOK {
		return nil
	}
	s := &ONTEasyMeshState{
		Available: true,
		FitAPDisabled: extractONTJSStringVar(src.Body, "fitApFt") == "1" &&
			extractONTJSStringVar(src.Body, "fitApEnable") == "1",
	}
	for _, rec := range src.Records {
		switch strings.ToLower(rec.Name) {
		case "steasymeshinfo":
			s.Enabled = rec.Fields["enable"] == "1"
		case "easymeshinfo":
			if v, err := strconv.Atoi(strings.TrimSpace(rec.Fields["Em2GRssiThreshold"])); err == nil {
				s.RSSIThreshold2G = &v
			}
			if v, err := strconv.Atoi(strings.TrimSpace(rec.Fields["Em5GRssiThreshold"])); err == nil {
				s.RSSIThreshold5G = &v
			}
		}
	}
	if raw := extractONTJSRawVar(src.Body, "staInfo"); raw != "" && raw != "''" && raw != `""` && raw != "null" {
		decoded := strings.TrimSpace(decodeHWHexString(raw))
		if strings.HasPrefix(decoded, "'") || strings.HasPrefix(decoded, `"`) {
			decoded = strings.Trim(decoded, `'"`)
		}
		if strings.HasPrefix(decoded, "{") {
			var root map[string]any
			if err := common.UnmarshalJsonStr(decoded, &root); err == nil {
				node := convertEasyMeshNode(root, "Controller")
				s.Topology = &node
			}
		}
	}
	return s
}

func parseDDNSFeature(src ontCollectedSource, wanPage *ontCollectedSource) *ONTDDNSState {
	if src.Status != http.StatusOK {
		return nil
	}
	s := &ONTDDNSState{
		Available: true,
		SupportedProviders: []string{
			"dyndns", "dyndns-static", "dyndns-custom",
			"qdns", "qdns-static", "gnudip", "gnudip.http",
			"no-ip", "easydns", "ORAY",
		},
		WANOptions: []ONTDDNSWANOption{},
		Rules:      []ONTDDNSRule{},
	}
	wanNames := map[string]string{}
	if wanPage != nil {
		for _, rec := range wanPage.Records {
			if rec.Name != "WANConnection" {
				continue
			}
			domain := rec.Fields["domain"]
			mode := rec.Fields["wanMode"]
			if mode == "" {
				mode = rec.Fields["Mode"]
			}
			svc := strings.ToUpper(rec.Fields["serviceList"] + rec.Fields["ServiceList"])
			ipv4 := rec.Fields["IPv4Enable"] + rec.Fields["ipv4Enable"]
			name := rec.Fields["name"]
			if name == "" {
				name = rec.Fields["Name"]
			}
			if domain != "" && name != "" {
				wanNames[domain] = name
			}
			if domain != "" && mode == "IP_Routed" && strings.Contains(ipv4, "1") &&
				svc != "TR069" && svc != "VOIP" && svc != "TR069_VOIP" {
				s.WANOptions = append(s.WANOptions, ONTDDNSWANOption{
					Domain:      domain,
					Name:        name,
					ServiceList: svc,
				})
			}
		}
	}
	for _, rec := range src.Records {
		if strings.EqualFold(rec.Name, "stDdns") && rec.Fields["domain"] != "" {
			dom := rec.Fields["domain"]
			wanDom := strings.Split(dom, ".X_HW_DDNSConfiguration")[0]
			port, _ := strconv.Atoi(rec.Fields["ServicePort"])
			s.Rules = append(s.Rules, ONTDDNSRule{
				Domain:         dom,
				WANDomain:      wanDom,
				WANName:        wanNames[wanDom],
				Enabled:        rec.Fields["DDNSCfgEnabled"] == "1",
				Provider:       rec.Fields["DDNSProvider"],
				Username:       rec.Fields["DDNSUsername"],
				Port:           port,
				DomainName:     rec.Fields["DDNSDomainName"],
				HostName:       rec.Fields["DDNSHostName"],
				SaltAddress:    rec.Fields["SaltAddress"],
				Status:         rec.Fields["Status"],
				LastError:      rec.Fields["LastError"],
				LastUpdateTime: rec.Fields["LastUpdateTime"],
			})
		}
	}
	return s
}

func parseUPnPFeature(src ontCollectedSource) *ONTUPnPState {
	if src.Status != http.StatusOK {
		return nil
	}
	s := &ONTUPnPState{
		Available:    true,
		Enabled:      extractONTJSStringVar(src.Body, "enblMainUpnp") == "1",
		SlaveEnabled: extractONTJSStringVar(src.Body, "enblSlvUpnp") == "1",
		PortMappings: []ONTUPnPMapping{},
	}
	for _, rec := range src.Records {
		if strings.EqualFold(rec.Name, "stUpnpPortMapping") {
			lease, _ := strconv.ParseUint(rec.Fields["PortMappingLeaseDuration"], 10, 64)
			s.PortMappings = append(s.PortMappings, ONTUPnPMapping{
				Enabled:        rec.Fields["PortMappingEnabled"] == "1",
				LeaseDuration:  lease,
				RemoteHost:     uint32StrToIPv4(rec.Fields["RemoteHost"]),
				ExternalPort:   rec.Fields["ExternalPort"],
				InternalPort:   rec.Fields["InternalPort"],
				Protocol:       rec.Fields["PortMappingProtocol"],
				InternalClient: uint32StrToIPv4(rec.Fields["InternalClient"]),
				Description:    rec.Fields["PortMappingDescription"],
			})
		}
	}
	return s
}

func parseDoSFeature(src ontCollectedSource) *ONTDoSState {
	if src.Status != http.StatusOK {
		return nil
	}
	cfgMode := strings.ToUpper(extractONTJSStringVar(src.Body, "CfgModeWord"))
	fltLevel := strings.ToUpper(extractONTJSStringVar(src.Body, "FltsecLevel"))
	if fltLevel == "" {
		fltLevel = "CUSTOM"
	}
	s := &ONTDoSState{
		Available:         true,
		FirewallLevel:     fltLevel,
		Editable:          fltLevel == "CUSTOM",
		PortScanSupported: cfgMode == "EGVDF2",
		PortScan:          extractONTJSStringVar(src.Body, "PortScanEnable") == "1",
	}
	for _, rec := range src.Records {
		if strings.EqualFold(rec.Name, "stDos") {
			s.SynFlood = rec.Fields["SynFloodEn"] == "1"
			s.IcmpEchoReply = rec.Fields["IcmpEchoReplyEn"] == "1"
			s.IcmpRedirect = rec.Fields["IcmpRedirectEn"] == "1"
			s.Land = rec.Fields["LandEn"] == "1"
			s.Smurf = rec.Fields["SmurfEn"] == "1"
			s.Winnuke = rec.Fields["WinnukeEn"] == "1"
			s.PingSweep = rec.Fields["PingSweepEn"] == "1"
			s.FragmentFlood = rec.Fields["FragmentFloodEn"] == "1"
		}
	}
	return s
}

func buildONTFeaturesFromSources(sources map[string]ontCollectedSource) *ONTFeatures {
	f := &ONTFeatures{CollectedAt: time.Now().Unix()}
	if s, ok := sources[ontPageOptic]; ok {
		f.Optic = parseOpticFeature(s)
	}
	if s, ok := sources[ontPageEth]; ok {
		f.Ethernet = parseEthernetFeature(s)
	}
	if s, ok := sources[ontPageDevice]; ok {
		f.Device = parseDeviceFeature(s)
	}
	if s, ok := sources[ontPageCollect]; ok {
		f.Collect = parseCollectFeature(s)
	}
	if s, ok := sources[ontPageMirrorPort]; ok {
		f.MirrorPort = parseMirrorPortFeature(s)
	}
	if s, ok := sources[ontPageRemoteMirror]; ok {
		f.RemoteMirror = parseRemoteMirrorFeature(s)
	}
	if s, ok := sources[ontPageLED]; ok {
		f.LED = parseLEDFeature(s)
	}
	if s, ok := sources[ontPageUSBHost]; ok {
		f.USB = parseUSBFeature(s)
	}
	if s, ok := sources[ontPageDLNA]; ok {
		f.DLNA = parseDLNAFeature(s)
	}
	if s, ok := sources[ontPageLANPublicIP]; ok {
		f.LANPublicIP = parseLANPublicIPFeature(s)
	}
	if s, ok := sources[ontPageEasyMesh]; ok {
		f.EasyMesh = parseEasyMeshFeature(s)
	}
	if s, ok := sources[ontPageDDNS]; ok {
		var wanPtr *ontCollectedSource
		if wanSrc, hasWan := sources["/html/bbsp/waninfo/waninfo.asp"]; hasWan {
			wanPtr = &wanSrc
		}
		f.DDNS = parseDDNSFeature(s, wanPtr)
	}
	if s, ok := sources[ontPageUPnP]; ok {
		f.UPnP = parseUPnPFeature(s)
	}
	if s, ok := sources[ontPageDoS]; ok {
		f.DoS = parseDoSFeature(s)
	}
	return f
}

// buildONTFeaturesFromPages derives basic read-only features from legacy saved
// snapshot pages when no structured Features object was stored yet.
func buildONTFeaturesFromPages(pages []ONTPage, lastSuccess int64) *ONTFeatures {
	if len(pages) == 0 {
		return nil
	}
	sources := map[string]ontCollectedSource{}
	for _, p := range pages {
		sources[p.Path] = ontCollectedSource{
			Path:    p.Path,
			Status:  http.StatusOK,
			Records: p.Records,
		}
	}
	f := buildONTFeaturesFromSources(sources)
	f.CollectedAt = lastSuccess
	return f
}

func (c *ontClient) enrichCollectedSource(ctx context.Context, path, body string, records []ONTRecord) (ontCollectedSource, []ONTRecord) {
	src := ontCollectedSource{
		Path:        path,
		Status:      http.StatusOK,
		Body:        body,
		ExtraBodies: map[string]string{},
		Records:     records,
	}
	switch path {
	case ontPageCollect:
		if st, code, err := c.request(ctx, http.MethodGet, "/html/ssmp/common/getCollectStatus.asp", nil); err == nil && code == http.StatusOK {
			src.ExtraBodies["status"] = st
			records = append(records, ONTRecord{Name: "CollectStatus", Fields: map[string]string{"Status": strings.TrimSpace(st)}})
		}
		if pct, code, err := c.request(ctx, http.MethodGet, "/html/ssmp/common/getCollectProgress.asp", nil); err == nil && code == http.StatusOK {
			src.ExtraBodies["progress"] = pct
			records = append(records, ONTRecord{Name: "CollectProgress", Fields: map[string]string{"Percentage": strings.TrimSpace(pct)}})
		}
	case ontPageMirrorPort:
		if resp, code, err := c.request(ctx, http.MethodPost, "/html/ssmp/mirrorportcfg/getmirrorport.cgi?&RequestFile=/html/ssmp/mirrorportcfg/mirrorportconfig.asp", url.Values{"MirrorPortGet": {"0"}}); err == nil && code == http.StatusOK {
			src.ExtraBodies["getmirrorport"] = resp
			records = append(records, ONTRecord{Name: "MirrorPort", Fields: map[string]string{"Raw": ontCleanText(decodeHWHexString(resp), c.config.Password)}})
		}
	case ontPageRemoteMirror:
		tok := extractONTCSRFTokenFromHTML(body)
		form := url.Values{}
		if tok != "" {
			form.Set("x.X_HW_Token", tok)
		}
		resp, code, err := c.request(ctx, http.MethodPost, "/html/bbsp/remotepktmirror/getchunkedcapt.cgi?RequestFile=html/bbsp/remotepktmirror/remotepktmirror.asp", form)
		src.ExtraBodies["getchunkedcapt_status"] = strconv.Itoa(code)
		if err == nil && code == http.StatusOK && !strings.Contains(resp, "ErrCode") {
			src.ExtraBodies["getchunkedcapt"] = resp
		} else if err == nil {
			if m := ontErrCodeRegex.FindStringSubmatch(resp); m != nil {
				src.ExtraBodies["getchunkedcapt_err"] = m[1]
			}
		}
		mirrorStart := extractONTJSStringVar(body, "MirrorStart")
		if mirrorStart != "" {
			records = append(records, ONTRecord{Name: "RemoteMirror", Fields: map[string]string{"MirrorStart": mirrorStart}})
		}
	case ontPageLED:
		sw := extractONTJSStringVar(body, "EnableLedSwitch")
		if sw != "" {
			records = append(records, ONTRecord{Name: "LED", Fields: map[string]string{"EnableLedSwitch": sw}})
		}
	case ontPageLANPublicIP:
		if data, code, err := c.request(ctx, http.MethodGet, "/html/bbsp/common/lanpublicipdata.asp", nil); err == nil && code == http.StatusOK && !strings.Contains(data, "txt_Password") {
			src.ExtraBodies["lanpublicipdata"] = data
			extra := extractONTRecords(`<script>`+data+`</script>`, c.config.Password)
			records = append(records, extra...)
			if len(records) == 0 {
				records = append(records, ONTRecord{Name: "LANPublicIP", Fields: map[string]string{"Status": "unconfigured"}})
			}
		}
	case ontPageDDNS:
		if len(records) == 0 {
			records = append(records, ONTRecord{Name: "DDNS", Fields: map[string]string{"Status": "unconfigured"}})
		}
	case ontPageUPnP:
		mainEn := extractONTJSStringVar(body, "enblMainUpnp")
		slvEn := extractONTJSStringVar(body, "enblSlvUpnp")
		if mainEn != "" {
			records = append(records, ONTRecord{Name: "UPnP", Fields: map[string]string{"MainEnabled": mainEn, "SlaveEnabled": slvEn}})
		}
	}
	src.Records = records
	return src, records
}
