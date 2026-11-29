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
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
)

var (
	ontCSRFInputAttrFirst = regexp.MustCompile(`(?i)<input\b[^>]*\b(?:id|name)\s*=\s*["'](?:hw)?onttoken["'][^>]*\bvalue\s*=\s*["']([0-9a-fA-F]{16,128})["']`)
	ontCSRFInputValFirst  = regexp.MustCompile(`(?i)<input\b[^>]*\bvalue\s*=\s*["']([0-9a-fA-F]{16,128})["'][^>]*\b(?:id|name)\s*=\s*["'](?:hw)?onttoken["']`)
	ontErrCodeRegex       = regexp.MustCompile(`var\s+ErrCode\s*=\s*["']([^"']+)["']`)
	ontRandStrRegex       = regexp.MustCompile(`\bvar\s+randstr\s*=\s*['"]([0-9a-fA-F]{16,128})['"]`)

	ontLEDOffDomainRegex     = regexp.MustCompile(`^InternetGatewayDevice\.X_HW_SSMPPDT\.Deviceinfo\.X_HW_LedOffTime\.[0-9]+$`)
	ontSFTPClientDomainRegex = regexp.MustCompile(`^InternetGatewayDevice\.X_HW_SFTP\.X_HW_SFTP_ClientInfo\.[0-9]+$`)
	ontDLNADirDomainRegex    = regexp.MustCompile(`^InternetGatewayDevice\.Services\.X_HW_DmsService\.Directory\.[0-9]+$`)
	ontPublicIPDomainRegex   = regexp.MustCompile(`^InternetGatewayDevice\.LANDevice\.1\.LANHostConfigManagement\.X_HW_PublicIPInterface\.[0-9]+$`)
	ontDDNSWANDomainRegex    = regexp.MustCompile(`^InternetGatewayDevice\.WANDevice\.[0-9]+\.WANConnectionDevice\.[0-9]+\.(?:WANIPConnection|WANPPPConnection)\.[0-9]+$`)
	ontDDNSRuleDomainRegex   = regexp.MustCompile(`^InternetGatewayDevice\.WANDevice\.[0-9]+\.WANConnectionDevice\.[0-9]+\.(?:WANIPConnection|WANPPPConnection)\.[0-9]+\.X_HW_DDNSConfiguration\.[0-9]+$`)
	ontMirrorIfaceRegex      = regexp.MustCompile(`^InternetGatewayDevice\.LANDevice\.1\.(?:LANEthernetInterfaceConfig|WLANConfiguration)\.[0-9]+$`)
)

type ONTMirrorPortInput struct {
	Enable      bool `json:"enable"`
	Src1        int  `json:"src1"`
	Src2        int  `json:"src2"`
	Dest        int  `json:"dest"`
	Type        int  `json:"type"`
	TimeMinutes int  `json:"time_minutes"`
}

type ONTRemoteMirrorInput struct {
	Action    string `json:"action"`
	SourceIP  string `json:"source_ip"`
	DestIP    string `json:"dest_ip"`
	Direction string `json:"direction"`
	Interface string `json:"interface"`
}

type ONTChunkedCaptureInput struct {
	Action     string `json:"action"`
	Mode       string `json:"mode"`
	MaxMinutes int    `json:"max_minutes"`
}

type ONTLEDModeInput struct {
	Mode string `json:"mode"`
}

type ONTLEDScheduleInput struct {
	Domain    string `json:"domain"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type ONTFTPServerInput struct {
	Enabled  bool    `json:"enabled"`
	Username string  `json:"username"`
	Password *string `json:"password,omitempty"`
	Port     int     `json:"port"`
	RootDir  string  `json:"root_dir"`
}

type ONTSFTPServerInput struct {
	Enabled    bool `json:"enabled"`
	Port       int  `json:"port"`
	LANEnable  bool `json:"lan_enable"`
	WANEnable  bool `json:"wan_enable"`
	MaxIdleSec int  `json:"max_idle_sec"`
}

type ONTSFTPClientInput struct {
	Domain     string  `json:"domain"`
	Enabled    bool    `json:"enabled"`
	Username   string  `json:"username"`
	Password   *string `json:"password,omitempty"`
	RootDir    string  `json:"root_dir"`
	Permission string  `json:"permission"`
}

type ONTDLNAInput struct {
	Enabled      bool   `json:"enabled"`
	ShareAllPath bool   `json:"share_all_path"`
	DirDomain    string `json:"dir_domain"`
	Directory    string `json:"directory"`
}

type ONTLANPublicIPInput struct {
	Domain     string `json:"domain"`
	Enabled    bool   `json:"enabled"`
	IPAddress  string `json:"ip_address"`
	SubnetMask string `json:"subnet_mask"`
}

type ONTEasyMeshInput struct {
	Enabled        *bool `json:"enabled,omitempty"`
	RSSIThreshold2G *int  `json:"rssi_threshold_2g,omitempty"`
	RSSIThreshold5G *int  `json:"rssi_threshold_5g,omitempty"`
}

type ONTDDNSInput struct {
	Domain      string  `json:"domain"`
	WANDomain   string  `json:"wan_domain"`
	Enabled     bool    `json:"enabled"`
	Provider    string  `json:"provider"`
	Username    string  `json:"username"`
	Password    *string `json:"password,omitempty"`
	Port        int     `json:"port"`
	DomainName  string  `json:"domain_name"`
	HostName    string  `json:"host_name"`
	SaltAddress string  `json:"salt_address"`
}

type ONTDoSInput struct {
	SynFlood      bool `json:"syn_flood"`
	IcmpEchoReply bool `json:"icmp_echo_reply"`
	IcmpRedirect  bool `json:"icmp_redirect"`
	Land          bool `json:"land"`
	Smurf         bool `json:"smurf"`
	Winnuke       bool `json:"winnuke"`
	PingSweep     bool `json:"ping_sweep"`
	PortScan      bool `json:"port_scan"`
	FragmentFlood bool `json:"fragment_flood"`
}

func extractONTCSRFTokenFromHTML(body string) string {
	if m := ontCSRFInputAttrFirst.FindStringSubmatch(body); m != nil {
		return m[1]
	}
	if m := ontCSRFInputValFirst.FindStringSubmatch(body); m != nil {
		return m[1]
	}
	return ""
}

func (m *ontMonitor) withSession(ctx context.Context, fn func(client *ontClient) error) error {
	m.opMu.Lock()
	defer m.opMu.Unlock()

	m.mu.Lock()
	if err := m.loadLocked(); err != nil {
		m.mu.Unlock()
		return err
	}
	if !m.config.Enabled {
		m.mu.Unlock()
		return errors.New("enable ONT monitoring first")
	}
	now := time.Now().Unix()
	loginBackoff := m.view.Error == "authentication" || m.view.Error == "login_busy" || m.view.Error == "locked"
	if loginBackoff && now < m.view.NextPoll {
		m.mu.Unlock()
		return errors.New("ONT login cooldown is active; wait until next scheduled poll")
	}
	if m.client == nil {
		m.client = newONTClient(m.config)
	}
	client := m.client
	m.mu.Unlock()

	if !client.authenticated {
		if _, code := client.login(ctx); code != "" {
			m.recordLoginError(code)
			return fmt.Errorf("ONT login failed: %s", code)
		}
	} else {
		body, status, err := client.request(ctx, http.MethodGet, "/index.asp", nil)
		if err != nil {
			return fmt.Errorf("ONT connection error: %w", err)
		}
		if !ontHasSession(body, status) {
			client.authenticated = false
			if _, code := client.login(ctx); code != "" {
				m.recordLoginError(code)
				return fmt.Errorf("ONT login failed: %s", code)
			}
		}
	}
	return fn(client)
}

func (m *ontMonitor) recordLoginError(code string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.view.Error = code
	if code == "authentication" || code == "login_busy" || code == "locked" {
		m.view.State = "error"
		backoff := time.Now().Add(15 * time.Minute).Unix()
		if backoff > m.view.NextPoll {
			m.view.NextPoll = backoff
		}
	}
}

func (c *ontClient) fetchPageWithToken(ctx context.Context, pagePath string) (string, string, error) {
	body, status, err := c.request(ctx, http.MethodGet, pagePath, nil)
	if err != nil {
		return "", "", err
	}
	if status == 401 || status == 403 || strings.Contains(body, "txt_Password") {
		c.authenticated = false
		if _, code := c.login(ctx); code != "" {
			return "", "", fmt.Errorf("ONT re-authentication failed: %s", code)
		}
		body, status, err = c.request(ctx, http.MethodGet, pagePath, nil)
		if err != nil {
			return "", "", err
		}
	}
	if status == 404 {
		return "", "", errors.New("feature page not supported by this ONT firmware")
	}
	if status != http.StatusOK || strings.Contains(body, "txt_Password") {
		return "", "", fmt.Errorf("failed to load ONT page (HTTP %d)", status)
	}
	tok := extractONTCSRFTokenFromHTML(body)
	if tok == "" {
		rawTok, st2, _ := c.request(ctx, http.MethodGet, "/html/ssmp/common/GetRandToken.asp", nil)
		if st2 == http.StatusOK && ontToken.MatchString(strings.TrimSpace(rawTok)) {
			tok = strings.TrimSpace(rawTok)
		} else {
			rawTok, st2, _ = c.request(ctx, http.MethodPost, "/asp/GetRandCount.asp", url.Values{})
			if st2 == http.StatusOK && ontToken.MatchString(strings.TrimSpace(rawTok)) {
				tok = strings.TrimSpace(rawTok)
			}
		}
	}
	if tok == "" {
		return "", "", errors.New("failed to acquire ONT CSRF token")
	}
	return tok, body, nil
}

func checkHuaweiCGIResponse(body string, status int) error {
	if status == 401 || status == 403 || strings.Contains(body, "txt_Password") {
		return errors.New("ONT rejected request (session expired or permission denied)")
	}
	if m := ontErrCodeRegex.FindStringSubmatch(body); m != nil && m[1] != "" && m[1] != "0" {
		return fmt.Errorf("ONT firmware rejected change (%s)", m[1])
	}
	if status >= 400 || strings.Contains(body, "<title>Failed</title>") {
		return fmt.Errorf("ONT rejected configuration change (HTTP %d)", status)
	}
	return nil
}

func checkHuaweiAJAXResponse(body string, status int) error {
	if status == 401 || status == 403 || strings.Contains(body, "txt_Password") {
		return errors.New("ONT rejected request (session expired or permission denied)")
	}
	if status >= 400 {
		return fmt.Errorf("ONT firmware returned HTTP %d", status)
	}
	decoded := strings.TrimSpace(decodeHWHexString(body))
	if decoded == "" {
		return nil
	}
	var res struct {
		Result int    `json:"result"`
		Error  string `json:"error"`
	}
	if err := common.UnmarshalJsonStr(decoded, &res); err != nil {
		if strings.Contains(decoded, "<title>Failed</title>") {
			return errors.New("ONT firmware rejected operation")
		}
		return nil
	}
	if res.Result != 0 {
		if res.Error != "" {
			return fmt.Errorf("ONT firmware error %s (code %d)", res.Error, res.Result)
		}
		return fmt.Errorf("ONT firmware rejected operation (code %d)", res.Result)
	}
	return nil
}

func (m *ontMonitor) reloadFeaturePageLocked(ctx context.Context, client *ontClient, pagePath string) *ONTFeatures {
	var src ontCollectedSource
	body, status, err := client.request(ctx, http.MethodGet, pagePath, nil)
	if err == nil && status == http.StatusOK && !strings.Contains(body, "txt_Password") {
		recs := extractONTRecords(body, client.config.Password)
		src, recs = client.enrichCollectedSource(ctx, pagePath, body, recs)
		_ = recs
	} else {
		return nil
	}
	var wanSrc *ontCollectedSource
	if pagePath == ontPageDDNS {
		if wanBody, wSt, wErr := client.request(ctx, http.MethodGet, "/html/bbsp/waninfo/waninfo.asp", nil); wErr == nil && wSt == http.StatusOK {
			base, _ := url.Parse(client.config.Address + "/html/bbsp/waninfo/waninfo.asp")
			wanSources := []string{}
			for _, ref := range ontScriptSource.FindAllStringSubmatch(wanBody, 32) {
				u, pErr := base.Parse(ref[1])
				if pErr == nil && (u.Path == "/html/bbsp/common/wan_dynamicinfo.asp" || u.Path == "/html/bbsp/common/wan_staticinfo.asp") {
					if data, dSt, dErr := client.request(ctx, http.MethodGet, u.RequestURI(), nil); dErr == nil && dSt == http.StatusOK {
						wanSources = append(wanSources, data)
					}
				}
			}
			wanSrc = &ontCollectedSource{Path: "/html/bbsp/waninfo/waninfo.asp", Status: http.StatusOK, Records: extractONTWANRecords(wanSources, client.config.Password)}
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.view.Features == nil {
		m.view.Features = &ONTFeatures{}
	}
	f := m.view.Features
	f.CollectedAt = time.Now().Unix()
	switch pagePath {
	case ontPageOptic:
		f.Optic = parseOpticFeature(src)
	case ontPageEth:
		f.Ethernet = parseEthernetFeature(src)
	case ontPageDevice:
		f.Device = parseDeviceFeature(src)
	case ontPageCollect:
		f.Collect = parseCollectFeature(src)
	case ontPageMirrorPort:
		f.MirrorPort = parseMirrorPortFeature(src)
	case ontPageRemoteMirror:
		prev := f.RemoteMirror
		updated := parseRemoteMirrorFeature(src)
		if updated != nil && prev != nil && updated.MirrorActive {
			if updated.SourceIP == "" {
				updated.SourceIP = prev.SourceIP
			}
			if updated.DestIP == "" {
				updated.DestIP = prev.DestIP
			}
		}
		f.RemoteMirror = updated
	case ontPageLED:
		f.LED = parseLEDFeature(src)
	case ontPageUSBHost:
		f.USB = parseUSBFeature(src)
	case ontPageDLNA:
		f.DLNA = parseDLNAFeature(src)
	case ontPageLANPublicIP:
		f.LANPublicIP = parseLANPublicIPFeature(src)
	case ontPageEasyMesh:
		f.EasyMesh = parseEasyMeshFeature(src)
	case ontPageDDNS:
		f.DDNS = parseDDNSFeature(src, wanSrc)
	case ontPageUPnP:
		f.UPnP = parseUPnPFeature(src)
	case ontPageDoS:
		f.DoS = parseDoSFeature(src)
	}
	replaced := false
	for i := range m.view.Pages {
		if m.view.Pages[i].Path == pagePath {
			m.view.Pages[i].Records = src.Records
			m.view.Pages[i].Error = ""
			replaced = true
			break
		}
	}
	if !replaced {
		m.view.Pages = append(m.view.Pages, ONTPage{Path: pagePath, Records: src.Records})
	}
	target := ontHistoryTarget(m.config.ONTConfig)
	if encoded, err := common.Marshal(ontSavedSnapshot{Pages: m.view.Pages, Features: m.view.Features, LastSuccess: m.view.LastSuccess}); err == nil {
		_ = model.SaveONTSnapshot(&model.ONTSnapshot{Target: target, Timestamp: time.Now().Unix(), Payload: string(encoded)})
	}
	return f
}

func GetONTCollectStatus() (*ONTCollectStatus, error) {
	var out *ONTCollectStatus
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageCollect)
		if f == nil || f.Collect == nil {
			return errors.New("failed to query ONT fault collection status")
		}
		out = f.Collect
		return nil
	})
	return out, err
}

func TriggerONTCollect() (*ONTCollectStatus, error) {
	var out *ONTCollectStatus
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageCollect)
		if err != nil {
			return err
		}
		form := url.Values{
			"FaultCmdParams": {"-1"},
			"FaultType":      {"-1"},
			"x.X_HW_Token":   {tok},
		}
		body, st, err := client.request(ctx, http.MethodPost, "/html/ssmp/collect/collectFaultInfo.cgi?RequestFile=html/ssmp/collect/collectInfo.asp", form)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageCollect)
		if f != nil {
			out = f.Collect
		}
		return nil
	})
	return out, err
}

func DownloadONTCollectArchive(ctx context.Context, onStream func(contentType, filename string, reader io.Reader) error) error {
	return opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageCollect)
		if err != nil {
			return err
		}
		form := url.Values{"x.X_HW_Token": {tok}}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			client.config.Address+"/html/ssmp/collect/colleInfodown.cgi?FileType=fault&RequestFile=html/ssmp/collect/collectInfo.asp",
			strings.NewReader(form.Encode()))
		if err != nil {
			return err
		}
		req.Header.Set("Referer", client.config.Address+ontPageCollect)
		req.Header.Set("Origin", client.config.Address)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		streamClient := &http.Client{
			Jar:           client.http.Jar,
			Transport:     client.http.Transport,
			Timeout:       90 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
		}
		resp, err := streamClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		ct := resp.Header.Get("Content-Type")
		if resp.StatusCode >= 400 || strings.Contains(strings.ToLower(ct), "text/html") {
			preview, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
			if err := checkHuaweiCGIResponse(string(preview), resp.StatusCode); err != nil {
				return err
			}
			return errors.New("diagnostic archive is not ready yet; run collection first")
		}
		filename := "ont-fault-diagnostics.tar.gz"
		if cd := resp.Header.Get("Content-Disposition"); cd != "" {
			if idx := strings.Index(strings.ToLower(cd), "filename="); idx >= 0 {
				rawName := strings.TrimSpace(cd[idx+9:])
				rawName = strings.Trim(rawName, `"' `)
				if semi := strings.IndexByte(rawName, ';'); semi >= 0 {
					rawName = rawName[:semi]
				}
				rawName = strings.Map(func(r rune) rune {
					if r == '/' || r == '\\' || r < 32 {
						return '_'
					}
					return r
				}, rawName)
				if rawName != "" {
					filename = rawName
				}
			}
		}
		return onStream(ct, filename, io.LimitReader(resp.Body, 64*1024*1024))
	})
}

func ApplyONTMirrorPort(input ONTMirrorPortInput) (*ONTMirrorPortState, error) {
	src1, src2, dest, typ, dur := input.Src1, input.Src2, input.Dest, input.Type, input.TimeMinutes
	if !input.Enable {
		dur = 0
	} else {
		if src1 == 0 && src2 == 0 {
			return nil, errors.New("select at least one source port")
		}
		validSrc := func(p int) bool { return p == 0 || (p >= 1 && p <= 8) || p == 10 }
		if !validSrc(src1) || !validSrc(src2) {
			return nil, errors.New("invalid source port")
		}
		if src1 == src2 {
			return nil, errors.New("source ports must be different")
		}
		if dest < 1 || dest > 8 {
			return nil, errors.New("select a valid LAN destination port")
		}
		if src1 == dest || src2 == dest {
			return nil, errors.New("source ports must differ from destination port")
		}
		if typ < 0 || typ > 2 {
			return nil, errors.New("invalid mirror traffic direction")
		}
		switch dur {
		case 5, 15, 30, 45, 60, 120:
		default:
			return nil, errors.New("mirror duration must be 5, 15, 30, 45, 60, or 120 minutes")
		}
	}
	var out *ONTMirrorPortState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageMirrorPort)
		if err != nil {
			return err
		}
		if !input.Enable {
			if raw, st, err := client.request(ctx, http.MethodPost, "/html/ssmp/mirrorportcfg/getmirrorport.cgi?&RequestFile=/html/ssmp/mirrorportcfg/mirrorportconfig.asp", url.Values{"MirrorPortGet": {"0"}}); err == nil && st == http.StatusOK {
				var cur struct {
					Src1 int `json:"src1"`
					Src2 int `json:"src2"`
					Dest int `json:"dest"`
					Type int `json:"type"`
				}
				if common.UnmarshalJsonStr(decodeHWHexString(raw), &cur) == nil && (cur.Src1 > 0 || cur.Src2 > 0) {
					src1, src2, dest, typ = cur.Src1, cur.Src2, cur.Dest, cur.Type
				}
			}
		}
		parm := fmt.Sprintf("%d %d %d %d %d", src1, src2, dest, typ, dur)
		form := url.Values{
			"MirrorPortSet": {parm},
			"x.X_HW_Token":  {tok},
		}
		body, st, err := client.request(ctx, http.MethodPost, "/html/ssmp/mirrorportcfg/setmirrorport.cgi?&RequestFile=/html/ssmp/mirrorportcfg/mirrorportconfig.asp", form)
		if err != nil {
			return err
		}
		if err := checkHuaweiAJAXResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageMirrorPort); f != nil {
			out = f.MirrorPort
		}
		return nil
	})
	return out, err
}

func ApplyONTRemoteMirror(input ONTRemoteMirrorInput) (*ONTRemoteMirrorState, error) {
	action := strings.ToLower(strings.TrimSpace(input.Action))
	if action != "start" && action != "stop" {
		return nil, errors.New("action must be start or stop")
	}
	var sipStr, dipStr, dir, classIface string
	if action == "start" {
		sip := net.ParseIP(strings.TrimSpace(input.SourceIP))
		dip := net.ParseIP(strings.TrimSpace(input.DestIP))
		if sip == nil || sip.To4() == nil || dip == nil || dip.To4() == nil {
			return nil, errors.New("valid source and destination IPv4 addresses are required")
		}
		sipStr = sip.String()
		dipStr = dip.String()
		dir = strings.TrimSpace(input.Direction)
		if dir != "ALL" && dir != "inbound" && dir != "outbound" {
			return nil, errors.New("direction must be ALL, inbound, or outbound")
		}
		iface := strings.TrimSpace(input.Interface)
		if iface == "" {
			iface = "ALL"
		}
		if iface != "ALL" && !ontMirrorIfaceRegex.MatchString(iface) {
			return nil, errors.New("invalid capture interface")
		}
		if iface != "ALL" {
			classIface = iface
		}
	}
	var out *ONTRemoteMirrorState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageRemoteMirror)
		if err != nil {
			return err
		}
		if action == "stop" {
			body, st, err := client.request(ctx, http.MethodPost, "/html/bbsp/remotepktmirror/stopmirpkgaction.cgi?RequestFile=html/bbsp/remotepktmirror/remotepktmirror.asp", url.Values{"x.X_HW_Token": {tok}})
			if err != nil {
				return err
			}
			if err := checkHuaweiCGIResponse(body, st); err != nil {
				return err
			}
		} else {
			form := url.Values{
				"x.sip":        {sipStr},
				"x.dip":        {dipStr},
				"x.X_HW_Token": {tok},
			}
			var actionURL string
			if dir == "ALL" {
				form.Set("y.X_HW_Dircetion", "inbound")
				form.Set("y.ClassInterface", classIface)
				form.Set("y.X_HW_Mirror", "1")
				form.Set("z.X_HW_Dircetion", "outbound")
				form.Set("z.ClassInterface", classIface)
				form.Set("z.X_HW_Mirror", "1")
				actionURL = "/html/bbsp/remotepktmirror/startmirpkgaction.cgi?x=InternetGatewayDevice.X_HW_DEBUG.BBSP.QosMirror&y=InternetGatewayDevice.QueueManagement.Classification&z=InternetGatewayDevice.QueueManagement.Classification&RequestFile=html/bbsp/remotepktmirror/remotepktmirror.asp"
			} else {
				form.Set("y.X_HW_Dircetion", dir)
				form.Set("y.ClassInterface", classIface)
				form.Set("y.X_HW_Mirror", "1")
				actionURL = "/html/bbsp/remotepktmirror/startmirpkgaction.cgi?x=InternetGatewayDevice.X_HW_DEBUG.BBSP.QosMirror&y=InternetGatewayDevice.QueueManagement.Classification&RequestFile=html/bbsp/remotepktmirror/remotepktmirror.asp"
			}
			body, st, err := client.request(ctx, http.MethodPost, actionURL, form)
			if err != nil {
				return err
			}
			if err := checkHuaweiCGIResponse(body, st); err != nil {
				return err
			}
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageRemoteMirror); f != nil {
			out = f.RemoteMirror
			if out != nil && action == "start" {
				opticalMonitor.mu.Lock()
				out.SourceIP = strings.TrimSpace(input.SourceIP)
				out.DestIP = strings.TrimSpace(input.DestIP)
				opticalMonitor.mu.Unlock()
			}
		}
		return nil
	})
	return out, err
}

func ApplyONTChunkedCapture(input ONTChunkedCaptureInput) (*ONTRemoteMirrorState, error) {
	action := strings.ToLower(strings.TrimSpace(input.Action))
	if action != "start" && action != "stop" {
		return nil, errors.New("action must be start or stop")
	}
	mode := strings.TrimSpace(input.Mode)
	if action == "start" {
		if mode != "Internet" && mode != "Voice" && mode != "Wireless" {
			return nil, errors.New("capture mode must be Internet, Voice, or Wireless")
		}
		if input.MaxMinutes < 5 || input.MaxMinutes > 43200 {
			return nil, errors.New("capture duration must be between 5 and 43200 minutes")
		}
	}
	var out *ONTRemoteMirrorState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, pageBody, err := client.fetchPageWithToken(ctx, ontPageRemoteMirror)
		if err != nil {
			return err
		}
		if action == "stop" {
			body, st, err := client.request(ctx, http.MethodPost, "/html/bbsp/remotepktmirror/stopchunkedcapt.cgi?RequestFile=html/bbsp/remotepktmirror/remotepktmirror.asp", url.Values{"x.X_HW_Token": {tok}})
			if err != nil {
				return err
			}
			if err := checkHuaweiCGIResponse(body, st); err != nil {
				return err
			}
		} else {
			randMatch := ontRandStrRegex.FindStringSubmatch(pageBody)
			if randMatch == nil {
				return errors.New("ONT packet capture token missing")
			}
			form := url.Values{
				"randstr":      {randMatch[1]},
				"proctype":     {mode},
				"maxminute":    {strconv.Itoa(input.MaxMinutes)},
				"privatepara":  {""},
				"x.X_HW_Token": {tok},
			}
			body, st, err := client.request(ctx, http.MethodPost, "/html/bbsp/remotepktmirror/startchunkedcapt.cgi?RequestFile=html/bbsp/remotepktmirror/remotepktmirror.asp", form)
			if err != nil {
				return err
			}
			if err := checkHuaweiCGIResponse(body, st); err != nil {
				return err
			}
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageRemoteMirror); f != nil {
			out = f.RemoteMirror
		}
		return nil
	})
	return out, err
}

func ApplyONTLEDMode(input ONTLEDModeInput) (*ONTLEDState, error) {
	val := ""
	switch strings.TrimSpace(input.Mode) {
	case "Enable":
		val = "0"
	case "Forbid":
		val = "1"
	case "ForbidDelay":
		val = "2"
	default:
		return nil, errors.New("LED mode must be Enable, Forbid, or ForbidDelay")
	}
	var out *ONTLEDState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageLED)
		if err != nil {
			return err
		}
		form := url.Values{
			"x.X_HW_LedSwitch": {val},
			"x.X_HW_Token":     {tok},
		}
		body, st, err := client.request(ctx, http.MethodPost, "/html/ssmp/ledcfg/set.cgi?x=InternetGatewayDevice.X_HW_SSMPPDT.Deviceinfo&RequestFile=html/ssmp/ledcfg/ledcfg.asp", form)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageLED); f != nil {
			out = f.LED
		}
		return nil
	})
	return out, err
}

func parseHHMMMinutes(raw string) (int, string, error) {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 2 {
		return 0, "", errors.New("time must use HH:MM format")
	}
	h, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || min < 0 || min > 59 {
		return 0, "", errors.New("invalid hour (00-23) or minute (00-59)")
	}
	return h*60 + min, fmt.Sprintf("%02d:%02d", h, min), nil
}

func SaveONTLEDSchedule(input ONTLEDScheduleInput) (*ONTLEDState, error) {
	startTotal, startStr, err := parseHHMMMinutes(input.StartTime)
	if err != nil {
		return nil, err
	}
	endTotal, endStr, err := parseHHMMMinutes(input.EndTime)
	if err != nil {
		return nil, err
	}
	if endTotal <= startTotal {
		return nil, errors.New("end time must be later than start time")
	}
	dom := strings.TrimSpace(input.Domain)
	if dom != "" && !ontLEDOffDomainRegex.MatchString(dom) {
		return nil, errors.New("invalid LED schedule domain")
	}
	var out *ONTLEDState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err = opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, body, err := client.fetchPageWithToken(ctx, ontPageLED)
		if err != nil {
			return err
		}
		current := parseLEDFeature(ontCollectedSource{Status: http.StatusOK, Body: body, Records: extractONTRecords(body, client.config.Password)})
		if current != nil {
			if dom == "" && len(current.Schedules) >= 4 {
				return errors.New("maximum of 4 LED off periods reached")
			}
			for _, ex := range current.Schedules {
				if ex.Domain == dom {
					continue
				}
				exStart, _, errS := parseHHMMMinutes(ex.StartTime)
				exEnd, _, errE := parseHHMMMinutes(ex.EndTime)
				if errS == nil && errE == nil && startTotal < exEnd && endTotal > exStart {
					return fmt.Errorf("schedule overlaps existing period %s–%s", ex.StartTime, ex.EndTime)
				}
			}
		}
		form := url.Values{
			"x.StartTime":  {startStr},
			"x.EndTime":    {endStr},
			"x.X_HW_Token": {tok},
		}
		actionURL := "/html/ssmp/ledcfg/add.cgi?x=InternetGatewayDevice.X_HW_SSMPPDT.Deviceinfo.X_HW_LedOffTime&RequestFile=html/ssmp/ledcfg/ledcfg.asp"
		if dom != "" {
			actionURL = "/html/ssmp/ledcfg/set.cgi?x=" + url.QueryEscape(dom) + "&RequestFile=html/ssmp/ledcfg/ledcfg.asp"
		}
		respBody, st, err := client.request(ctx, http.MethodPost, actionURL, form)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(respBody, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageLED); f != nil {
			out = f.LED
		}
		return nil
	})
	return out, err
}

func DeleteONTLEDSchedule(domain string) (*ONTLEDState, error) {
	dom := strings.TrimSpace(domain)
	if !ontLEDOffDomainRegex.MatchString(dom) {
		return nil, errors.New("invalid LED schedule domain")
	}
	var out *ONTLEDState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageLED)
		if err != nil {
			return err
		}
		form := url.Values{
			dom:            {""},
			"x.X_HW_Token": {tok},
		}
		body, st, err := client.request(ctx, http.MethodPost, "/html/ssmp/ledcfg/del.cgi?RequestFile=html/ssmp/ledcfg/ledcfg.asp", form)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageLED); f != nil {
			out = f.LED
		}
		return nil
	})
	return out, err
}

func validateONTUSBPath(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return "/mnt/usb/", nil
	}
	if strings.HasPrefix(p, "/") {
		if !strings.HasPrefix(p, "/mnt/usb/") && !strings.HasPrefix(p, "/mnt/usb") {
			return "", errors.New("USB directory path must be under /mnt/usb")
		}
	} else {
		p = "/mnt/usb/" + p
	}
	if len(p) > 256 || strings.Contains(p, "..") || strings.ContainsAny(p, `<>"'{}[]\^#|`) {
		return "", errors.New("invalid USB directory path")
	}
	return p, nil
}

func validateONTStoragePassword(pwd, username string) error {
	if len(pwd) < 8 || len(pwd) > 256 {
		return errors.New("password must be 8–256 characters")
	}
	if strings.ContainsRune(pwd, ' ') || strings.EqualFold(pwd, username) {
		return errors.New("password must not contain spaces or equal username")
	}
	var lower, upper, digit, special bool
	for _, r := range pwd {
		switch {
		case unicode.IsLower(r):
			lower = true
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			digit = true
		default:
			special = true
		}
	}
	classes := 0
	for _, ok := range []bool{lower, upper, digit, special} {
		if ok {
			classes++
		}
	}
	if classes < 2 {
		return errors.New("password must include at least two character classes")
	}
	return nil
}

func ApplyONTFTPServer(input ONTFTPServerInput) (*ONTUSBStorageState, error) {
	user := strings.TrimSpace(input.Username)
	var rootDir string
	if input.Enabled {
		if user == "" || len(user) > 256 || strings.EqualFold(user, "anonymous") || strings.ContainsAny(user, " <>\"'{}[]\\^#|") {
			return nil, errors.New("invalid FTP username")
		}
		if input.Port < 1 || input.Port > 65535 {
			return nil, errors.New("FTP port must be 1–65535")
		}
		var err error
		rootDir, err = validateONTUSBPath(input.RootDir)
		if err != nil {
			return nil, err
		}
		if input.Password != nil && *input.Password != "" {
			if err := validateONTStoragePassword(*input.Password, user); err != nil {
				return nil, err
			}
		}
	}
	var out *ONTUSBStorageState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageUSBHost)
		if err != nil {
			return err
		}
		form := url.Values{
			"x.X_HW_Token": {tok},
		}
		if !input.Enabled {
			form.Set("x.FtpEnable", "0")
		} else {
			form.Set("x.FtpEnable", "1")
			form.Set("x.FtpUserName", user)
			form.Set("x.FtpPort", strconv.Itoa(input.Port))
			form.Set("x.FtpRoorDir", rootDir)
			if input.Password != nil && *input.Password != "" {
				form.Set("x.FtpPassword", *input.Password)
			}
		}
		body, st, err := client.request(ctx, http.MethodPost, "/html/ssmp/usbftp/setajax.cgi?x=InternetGatewayDevice.X_HW_ServiceManage&RequestFile=html/ssmp/usbftp/usbhost.asp", form)
		if err != nil {
			return err
		}
		if err := checkHuaweiAJAXResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageUSBHost); f != nil {
			out = f.USB
		}
		return nil
	})
	return out, err
}

func ApplyONTSFTPServer(input ONTSFTPServerInput) (*ONTUSBStorageState, error) {
	if input.Port < 1 || input.Port > 65535 {
		return nil, errors.New("SFTP port must be 1–65535")
	}
	if input.MaxIdleSec < 60 || input.MaxIdleSec > 300 {
		return nil, errors.New("SFTP max idle time must be 60–300 seconds")
	}
	boolInt := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	var out *ONTUSBStorageState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageUSBHost)
		if err != nil {
			return err
		}
		form := url.Values{
			"x.SftpEnable":     {boolInt(input.Enabled)},
			"x.SftpPort":       {strconv.Itoa(input.Port)},
			"x.SftpLANEnable":  {boolInt(input.LANEnable)},
			"x.SftpWANEnable":  {boolInt(input.WANEnable)},
			"x.SftpMaxIdleDur": {strconv.Itoa(input.MaxIdleSec)},
			"x.X_HW_Token":     {tok},
		}
		body, st, err := client.request(ctx, http.MethodPost, "/html/ssmp/usbftp/setajax.cgi?x=InternetGatewayDevice.X_HW_SFTP.X_HW_SFTP_ServerInfo&RequestFile=html/ssmp/usbftp/usbhost.asp", form)
		if err != nil {
			return err
		}
		if err := checkHuaweiAJAXResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageUSBHost); f != nil {
			out = f.USB
		}
		return nil
	})
	return out, err
}

func SaveONTSFTPClient(input ONTSFTPClientInput) (*ONTUSBStorageState, error) {
	dom := strings.TrimSpace(input.Domain)
	if dom != "" && !ontSFTPClientDomainRegex.MatchString(dom) {
		return nil, errors.New("invalid SFTP client domain")
	}
	user := strings.TrimSpace(input.Username)
	if user == "" || len(user) > 64 || strings.ContainsAny(user, " <>\"'{}[]\\^#|") {
		return nil, errors.New("invalid SFTP username")
	}
	rootDir, err := validateONTUSBPath(input.RootDir)
	if err != nil {
		return nil, err
	}
	permVal := "0"
	switch strings.TrimSpace(input.Permission) {
	case "read_only":
		permVal = "1"
	case "read_write", "":
		permVal = "0"
	default:
		return nil, errors.New("permission must be read_only or read_write")
	}
	if dom == "" && (input.Password == nil || *input.Password == "") {
		return nil, errors.New("password is required for new SFTP client")
	}
	if input.Password != nil && *input.Password != "" {
		if err := validateONTStoragePassword(*input.Password, user); err != nil {
			return nil, err
		}
	}
	en := "0"
	if input.Enabled {
		en = "1"
	}
	var out *ONTUSBStorageState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err = opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageUSBHost)
		if err != nil {
			return err
		}
		form := url.Values{
			"x.SftpEnable":   {en},
			"x.SftpUserName": {user},
			"x.SftpRoorDir":  {rootDir},
			"x.EncryptMode":  {"0"},
			"x.Permission":   {permVal},
			"x.X_HW_Token":   {tok},
		}
		if input.Password != nil && *input.Password != "" {
			form.Set("x.SftpPassword", *input.Password)
		}
		actionURL := "/html/ssmp/usbftp/add.cgi?x=InternetGatewayDevice.X_HW_SFTP.X_HW_SFTP_ClientInfo&RequestFile=html/ssmp/usbftp/usbhost.asp"
		if dom != "" {
			actionURL = "/html/ssmp/usbftp/set.cgi?x=" + url.QueryEscape(dom) + "&RequestFile=html/ssmp/usbftp/usbhost.asp"
		}
		body, st, err := client.request(ctx, http.MethodPost, actionURL, form)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageUSBHost); f != nil {
			out = f.USB
		}
		return nil
	})
	return out, err
}

func DeleteONTSFTPClient(domain string) (*ONTUSBStorageState, error) {
	dom := strings.TrimSpace(domain)
	if !ontSFTPClientDomainRegex.MatchString(dom) {
		return nil, errors.New("invalid SFTP client domain")
	}
	var out *ONTUSBStorageState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageUSBHost)
		if err != nil {
			return err
		}
		body, st, err := client.request(ctx, http.MethodPost, "/html/ssmp/usbftp/del.cgi?&RequestFile=html/ssmp/usbftp/usbhost.asp", url.Values{
			dom:            {""},
			"x.X_HW_Token": {tok},
		})
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageUSBHost); f != nil {
			out = f.USB
		}
		return nil
	})
	return out, err
}

func ApplyONTDLNA(input ONTDLNAInput) (*ONTDLNAState, error) {
	dirDom := strings.TrimSpace(input.DirDomain)
	if dirDom != "" && !ontDLNADirDomainRegex.MatchString(dirDom) {
		return nil, errors.New("invalid DLNA directory domain")
	}
	dirPath := strings.TrimSpace(input.Directory)
	if !input.ShareAllPath {
		if dirPath == "" || len(dirPath) > 503 || strings.Contains(dirPath, "..") {
			return nil, errors.New("valid DLNA directory path (1–503 chars) is required")
		}
	}
	boolInt := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	var out *ONTDLNAState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageDLNA)
		if err != nil {
			return err
		}
		form := url.Values{
			"x.Enable":       {boolInt(input.Enabled)},
			"x.ShareAllPath": {boolInt(input.ShareAllPath)},
			"x.X_HW_Token":   {tok},
		}
		actionURL := "/html/ssmp/dlna/set.cgi?x=InternetGatewayDevice.Services.X_HW_DmsService&RequestFile=html/ssmp/dlna/dlna.asp"
		if !input.ShareAllPath {
			form.Set("Add_y.ContentDirectory", dirPath)
			if dirDom == "" {
				actionURL = "/html/ssmp/dlna/complex.cgi?x=InternetGatewayDevice.Services.X_HW_DmsService&Add_y=InternetGatewayDevice.Services.X_HW_DmsService.Directory&RequestFile=html/ssmp/dlna/dlna.asp"
			} else {
				actionURL = "/html/ssmp/dlna/set.cgi?x=InternetGatewayDevice.Services.X_HW_DmsService&Add_y=" + url.QueryEscape(dirDom) + "&RequestFile=html/ssmp/dlna/dlna.asp"
			}
		}
		body, st, err := client.request(ctx, http.MethodPost, actionURL, form)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageDLNA); f != nil {
			out = f.DLNA
		}
		return nil
	})
	return out, err
}

func DeleteONTDLNADirectory(domain string) (*ONTDLNAState, error) {
	dom := strings.TrimSpace(domain)
	if !ontDLNADirDomainRegex.MatchString(dom) {
		return nil, errors.New("invalid DLNA directory domain")
	}
	var out *ONTDLNAState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageDLNA)
		if err != nil {
			return err
		}
		body, st, err := client.request(ctx, http.MethodPost, "/html/ssmp/dlna/del.cgi?RequestFile=html/ssmp/dlna/dlna.asp", url.Values{
			dom:            {""},
			"x.X_HW_Token": {tok},
		})
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageDLNA); f != nil {
			out = f.DLNA
		}
		return nil
	})
	return out, err
}

func validatePublicIPAndMask(ipStr, maskStr string) error {
	ip := net.ParseIP(strings.TrimSpace(ipStr)).To4()
	if ip == nil {
		return errors.New("valid IPv4 address is required")
	}
	maskIP := net.ParseIP(strings.TrimSpace(maskStr)).To4()
	if maskIP == nil {
		return errors.New("valid IPv4 subnet mask is required")
	}
	mask := net.IPMask(maskIP)
	ones, bits := mask.Size()
	if bits != 32 || ones < 24 || ones > 30 {
		return errors.New("subnet mask must be contiguous and between /24 and /30")
	}
	ipU := binary.BigEndian.Uint32(ip)
	maskU := binary.BigEndian.Uint32(maskIP)
	host := ipU & ^maskU
	bcast := ^maskU
	if host == 0 || host == bcast {
		return errors.New("IP address cannot be network or broadcast address")
	}
	return nil
}

func SaveONTLANPublicIP(input ONTLANPublicIPInput) (*ONTLANPublicIPState, error) {
	dom := strings.TrimSpace(input.Domain)
	if dom != "" && !ontPublicIPDomainRegex.MatchString(dom) {
		return nil, errors.New("invalid LAN public IP domain")
	}
	if input.Enabled {
		if err := validatePublicIPAndMask(input.IPAddress, input.SubnetMask); err != nil {
			return nil, err
		}
	}
	var out *ONTLANPublicIPState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageLANPublicIP)
		if err != nil {
			return err
		}
		form := url.Values{"x.X_HW_Token": {tok}}
		if input.Enabled {
			form.Set("x.Enable", "1")
			form.Set("x.IPAddress", strings.TrimSpace(input.IPAddress))
			form.Set("x.SubnetMask", strings.TrimSpace(input.SubnetMask))
		} else {
			form.Set("x.Enable", "0")
		}
		actionURL := "/html/bbsp/lanpublicip/add.cgi?x=InternetGatewayDevice.LANDevice.1.LANHostConfigManagement.X_HW_PublicIPInterface&RequestFile=html/bbsp/lanpublicip/lanpublicip.asp"
		if dom != "" {
			actionURL = "/html/bbsp/lanpublicip/set.cgi?x=" + url.QueryEscape(dom) + "&RequestFile=html/bbsp/lanpublicip/lanpublicip.asp"
		}
		body, st, err := client.request(ctx, http.MethodPost, actionURL, form)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageLANPublicIP); f != nil {
			out = f.LANPublicIP
		}
		return nil
	})
	return out, err
}

func DeleteONTLANPublicIP(domain string) (*ONTLANPublicIPState, error) {
	dom := strings.TrimSpace(domain)
	if !ontPublicIPDomainRegex.MatchString(dom) {
		return nil, errors.New("invalid LAN public IP domain")
	}
	var out *ONTLANPublicIPState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageLANPublicIP)
		if err != nil {
			return err
		}
		body, st, err := client.request(ctx, http.MethodPost,
			"/html/bbsp/lanpublicip/del.cgi?x=InternetGatewayDevice.LANDevice.1.LANHostConfigManagement.X_HW_PublicIPInterface&RequestFile=html/bbsp/lanpublicip/lanpublicip.asp",
			url.Values{dom: {""}, "x.X_HW_Token": {tok}},
		)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageLANPublicIP); f != nil {
			out = f.LANPublicIP
		}
		return nil
	})
	return out, err
}

func ApplyONTEasyMesh(input ONTEasyMeshInput) (*ONTEasyMeshState, error) {
	if input.Enabled == nil && input.RSSIThreshold2G == nil && input.RSSIThreshold5G == nil {
		return nil, errors.New("specify EasyMesh enable state or RSSI thresholds")
	}
	if input.RSSIThreshold2G != nil && (*input.RSSIThreshold2G < -100 || *input.RSSIThreshold2G > -55) {
		return nil, errors.New("2.4 GHz roaming RSSI threshold must be between -100 and -55 dBm")
	}
	if input.RSSIThreshold5G != nil && (*input.RSSIThreshold5G < -100 || *input.RSSIThreshold5G > -55) {
		return nil, errors.New("5 GHz roaming RSSI threshold must be between -100 and -55 dBm")
	}
	var out *ONTEasyMeshState
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		if input.Enabled != nil {
			tok, _, err := client.fetchPageWithToken(ctx, ontPageEasyMesh)
			if err != nil {
				return err
			}
			statsVal := "0"
			if *input.Enabled {
				statsVal = "1"
			}
			body, st, err := client.request(ctx, http.MethodPost, "/html/amp/wlaninfo/setEasyMeshEnable.cgi?RequestFile=html/amp/wlaninfo/easymeshTopo.asp", url.Values{
				"Stats":        {statsVal},
				"x.X_HW_Token": {tok},
			})
			if err != nil {
				return err
			}
			if err := checkHuaweiCGIResponse(body, st); err != nil {
				return err
			}
		}
		if input.RSSIThreshold2G != nil && input.RSSIThreshold5G != nil {
			tok, _, err := client.fetchPageWithToken(ctx, ontPageEasyMesh)
			if err != nil {
				return err
			}
			body, st, err := client.request(ctx, http.MethodPost, "/html/amp/wlaninfo/set.cgi?x=InternetGatewayDevice.EasyMesh&RequestFile=html/amp/wlaninfo/easymeshTopo.asp", url.Values{
				"x.Em2GRssiThreshold": {strconv.Itoa(*input.RSSIThreshold2G)},
				"x.Em5GRssiThreshold": {strconv.Itoa(*input.RSSIThreshold5G)},
				"x.X_HW_Token":        {tok},
			})
			if err != nil {
				return err
			}
			if err := checkHuaweiCGIResponse(body, st); err != nil {
				return err
			}
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageEasyMesh); f != nil {
			out = f.EasyMesh
		}
		return nil
	})
	return out, err
}

func isAllowedDDNSProvider(p string) bool {
	switch p {
	case "dyndns", "dyndns-static", "dyndns-custom", "qdns", "qdns-static", "gnudip", "gnudip.http", "no-ip", "easydns", "ORAY":
		return true
	default:
		return false
	}
}

func SaveONTDDNS(input ONTDDNSInput) (*ONTDDNSState, error) {
	dom := strings.TrimSpace(input.Domain)
	wanDom := strings.TrimSpace(input.WANDomain)
	if dom != "" && !ontDDNSRuleDomainRegex.MatchString(dom) {
		return nil, errors.New("invalid DDNS rule domain")
	}
	if dom == "" && !ontDDNSWANDomainRegex.MatchString(wanDom) {
		return nil, errors.New("select a valid WAN connection for DDNS")
	}
	if !isAllowedDDNSProvider(strings.TrimSpace(input.Provider)) {
		return nil, errors.New("unsupported DDNS service provider")
	}
	if input.Port < 1 || input.Port > 65535 {
		return nil, errors.New("DDNS service port must be 1–65535")
	}
	if strings.TrimSpace(input.DomainName) == "" || strings.TrimSpace(input.HostName) == "" || strings.TrimSpace(input.Username) == "" {
		return nil, errors.New("DDNS hostname, domain name, and username are required")
	}
	if dom == "" && (input.Password == nil || *input.Password == "") {
		return nil, errors.New("DDNS password is required for new rule")
	}
	var out *ONTDDNSState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageDDNS)
		if err != nil {
			return err
		}
		en := "0"
		if input.Enabled {
			en = "1"
		}
		form := url.Values{
			"x.DDNSCfgEnabled": {en},
			"x.DDNSProvider":   {strings.TrimSpace(input.Provider)},
			"x.DDNSUsername":   {strings.TrimSpace(input.Username)},
			"x.ServicePort":    {strconv.Itoa(input.Port)},
			"x.DDNSDomainName": {strings.TrimSpace(input.DomainName)},
			"x.DDNSHostName":   {strings.TrimSpace(input.HostName)},
			"x.X_HW_Token":     {tok},
		}
		if strings.TrimSpace(input.Provider) == "gnudip.http" && strings.TrimSpace(input.SaltAddress) != "" {
			form.Set("x.SaltAddress", strings.TrimSpace(input.SaltAddress))
		}
		if input.Password != nil && *input.Password != "" {
			form.Set("x.DDNSPassword", *input.Password)
		}
		actionURL := "/html/bbsp/ddns/add.cgi?x=" + url.QueryEscape(wanDom+".X_HW_DDNSConfiguration") + "&RequestFile=html/bbsp/ddns/ddns_tedata.asp"
		if dom != "" {
			actionURL = "/html/bbsp/ddns/set.cgi?x=" + url.QueryEscape(dom) + "&RequestFile=html/bbsp/ddns/ddns_tedata.asp"
		}
		body, st, err := client.request(ctx, http.MethodPost, actionURL, form)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageDDNS); f != nil {
			out = f.DDNS
		}
		return nil
	})
	return out, err
}

func DeleteONTDDNS(domain string) (*ONTDDNSState, error) {
	dom := strings.TrimSpace(domain)
	if !ontDDNSRuleDomainRegex.MatchString(dom) {
		return nil, errors.New("invalid DDNS rule domain")
	}
	var out *ONTDDNSState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageDDNS)
		if err != nil {
			return err
		}
		body, st, err := client.request(ctx, http.MethodPost, "/html/bbsp/ddns/del.cgi?RequestFile=html/bbsp/ddns/ddns_tedata.asp", url.Values{
			dom:            {""},
			"x.X_HW_Token": {tok},
		})
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageDDNS); f != nil {
			out = f.DDNS
		}
		return nil
	})
	return out, err
}

func ApplyONTUPnP(enabled bool) (*ONTUPnPState, error) {
	val := "0"
	if enabled {
		val = "1"
	}
	var out *ONTUPnPState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageUPnP)
		if err != nil {
			return err
		}
		body, st, err := client.request(ctx, http.MethodPost,
			"/html/bbsp/upnp/set.cgi?x=InternetGatewayDevice.X_HW_MainUPnP&y=InternetGatewayDevice.X_HW_SlvUPnP&RequestFile=html/bbsp/upnp/upnp.asp",
			url.Values{
				"x.Enable":     {val},
				"y.Enable":     {val},
				"x.X_HW_Token": {tok},
			},
		)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageUPnP); f != nil {
			out = f.UPnP
		}
		return nil
	})
	return out, err
}

func ApplyONTDoS(input ONTDoSInput) (*ONTDoSState, error) {
	bVal := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	var out *ONTDoSState
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, pageBody, err := client.fetchPageWithToken(ctx, ontPageDoS)
		if err != nil {
			return err
		}
		cur := parseDoSFeature(ontCollectedSource{Status: http.StatusOK, Body: pageBody, Records: extractONTRecords(pageBody, client.config.Password)})
		if cur != nil && !cur.Editable {
			return errors.New("ONT firewall level is not Custom; switch firewall level to Custom before editing DoS filters")
		}
		if cur != nil && cur.PortScanSupported {
			psBody, psSt, psErr := client.request(ctx, http.MethodPost,
				"/html/bbsp/Dos/set.cgi?x=InternetGatewayDevice.X_HW_Security&RequestFile=html/bbsp/Dos/Dos.asp",
				url.Values{"x.PortScanEnable": {bVal(input.PortScan)}, "x.X_HW_Token": {tok}},
			)
			if psErr != nil {
				return psErr
			}
			if err := checkHuaweiCGIResponse(psBody, psSt); err != nil {
				return err
			}
			tok, _, err = client.fetchPageWithToken(ctx, ontPageDoS)
			if err != nil {
				return err
			}
		}
		form := url.Values{
			"x.SynFloodEn":      {bVal(input.SynFlood)},
			"x.IcmpEchoReplyEn": {bVal(input.IcmpEchoReply)},
			"x.IcmpRedirectEn":  {bVal(input.IcmpRedirect)},
			"x.LandEn":          {bVal(input.Land)},
			"x.SmurfEn":         {bVal(input.Smurf)},
			"x.WinnukeEn":       {bVal(input.Winnuke)},
			"x.PingSweepEn":     {bVal(input.PingSweep)},
			"x.X_HW_Token":      {tok},
		}
		if cur != nil && cur.PortScanSupported {
			form.Set("x.FragmentFloodEn", bVal(input.FragmentFlood))
		}
		body, st, err := client.request(ctx, http.MethodPost,
			"/html/bbsp/Dos/set.cgi?x=InternetGatewayDevice.X_HW_Security.Dosfilter&RequestFile=html/bbsp/Dos/Dos.asp",
			form,
		)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageDoS); f != nil {
			out = f.DoS
		}
		return nil
	})
	return out, err
}

func UpdateONTDeviceAlias(alias string) (*ONTDeviceSummary, error) {
	trimmed := strings.TrimSpace(alias)
	if len(trimmed) > 64 {
		return nil, errors.New("device alias must be at most 64 characters")
	}
	var out *ONTDeviceSummary
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		tok, _, err := client.fetchPageWithToken(ctx, ontPageDevice)
		if err != nil {
			return err
		}
		body, st, err := client.request(ctx, http.MethodPost,
			"/html/ssmp/deviceinfo/set.cgi?x=InternetGatewayDevice.DeviceInfo&RequestFile=html/ssmp/deviceinfo/deviceinfo.asp",
			url.Values{"x.X_HW_DeviceAlias": {trimmed}, "x.X_HW_Token": {tok}},
		)
		if err != nil {
			return err
		}
		if err := checkHuaweiCGIResponse(body, st); err != nil {
			return err
		}
		if f := opticalMonitor.reloadFeaturePageLocked(ctx, client, ontPageDevice); f != nil {
			out = f.Device
		}
		return nil
	})
	return out, err
}

func RefreshONTSection(section string) (*ONTFeatures, error) {
	pathMap := map[string]string{
		"optic":         ontPageOptic,
		"ethernet":      ontPageEth,
		"device":        ontPageDevice,
		"collect":       ontPageCollect,
		"mirror_port":   ontPageMirrorPort,
		"remote_mirror": ontPageRemoteMirror,
		"led":           ontPageLED,
		"usb":           ontPageUSBHost,
		"dlna":          ontPageDLNA,
		"lan_public_ip": ontPageLANPublicIP,
		"easymesh":      ontPageEasyMesh,
		"ddns":          ontPageDDNS,
		"upnp":          ontPageUPnP,
		"dos":           ontPageDoS,
	}
	pagePath, ok := pathMap[strings.TrimSpace(section)]
	if !ok {
		return nil, errors.New("unknown ONT section")
	}
	var out *ONTFeatures
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := opticalMonitor.withSession(ctx, func(client *ontClient) error {
		out = opticalMonitor.reloadFeaturePageLocked(ctx, client, pagePath)
		if out == nil {
			return errors.New("failed to refresh ONT section")
		}
		return nil
	})
	return out, err
}
