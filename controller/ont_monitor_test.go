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

package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestONTFeatureControllersRejectNonMasterAndInvalidPayloads(t *testing.T) {
	gin.SetMode(gin.TestMode)
	prevMaster := common.IsMasterNode
	t.Cleanup(func() { common.IsMasterNode = prevMaster })

	t.Run("non-master node rejects actions", func(t *testing.T) {
		common.IsMasterNode = false
		handlers := []struct {
			name    string
			method  string
			target  string
			body    string
			handler gin.HandlerFunc
		}{
			{"refresh section", http.MethodPost, "/api/system/ont/section/refresh", `{"section":"optic"}`, RefreshONTSection},
			{"collect status", http.MethodGet, "/api/system/ont/collect/status", "", GetONTCollectStatus},
			{"collect start", http.MethodPost, "/api/system/ont/collect/start", "", StartONTCollect},
			{"collect download", http.MethodGet, "/api/system/ont/collect/download", "", DownloadONTCollect},
			{"mirror port", http.MethodPost, "/api/system/ont/mirror-port", `{}`, ApplyONTMirrorPort},
			{"led delete", http.MethodDelete, "/api/system/ont/led/schedule", `{"domain":"x"}`, DeleteONTLEDSchedule},
			{"dos", http.MethodPost, "/api/system/ont/dos", `{}`, ApplyONTDoS},
		}
		for _, tc := range handlers {
			t.Run(tc.name, func(t *testing.T) {
				rec := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(rec)
				c.Request = httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
				c.Request.Header.Set("Content-Type", "application/json")
				tc.handler(c)
				require.Equal(t, http.StatusServiceUnavailable, rec.Code)
				assert.Contains(t, rec.Body.String(), `"success":false`)
			})
		}
	})

	common.IsMasterNode = true

	t.Run("malformed json returns 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/system/ont/ddns", strings.NewReader("{bad"))
		c.Request.Header.Set("Content-Type", "application/json")
		SaveONTDDNS(c)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), "Invalid ONT request payload")
	})

	t.Run("validation errors return 400 before touching router", func(t *testing.T) {
		cases := []struct {
			name    string
			method  string
			target  string
			body    string
			handler gin.HandlerFunc
			errPart string
		}{
			{"unknown section", http.MethodPost, "/api/system/ont/section/refresh", `{"section":"bad"}`, RefreshONTSection, "unknown ONT section"},
			{"alias too long", http.MethodPost, "/api/system/ont/device-alias", `{"alias":"` + strings.Repeat("a", 65) + `"}`, UpdateONTDeviceAlias, "at most 64"},
			{"mirror same port", http.MethodPost, "/api/system/ont/mirror-port", `{"enable":true,"src1":1,"dest":1,"type":2,"time_minutes":15}`, ApplyONTMirrorPort, "must differ"},
			{"remote mirror ip", http.MethodPost, "/api/system/ont/remote-mirror", `{"action":"start","source_ip":"bad","dest_ip":"192.168.1.2","direction":"ALL","interface":"ALL"}`, ApplyONTRemoteMirror, "IPv4"},
			{"chunked bounds", http.MethodPost, "/api/system/ont/chunked-capture", `{"action":"start","mode":"Internet","max_minutes":99999}`, ApplyONTChunkedCapture, "5 and 43200"},
			{"led mode", http.MethodPost, "/api/system/ont/led/mode", `{"mode":"Invalid"}`, ApplyONTLEDMode, "Enable, Forbid, or ForbidDelay"},
			{"led schedule domain", http.MethodDelete, "/api/system/ont/led/schedule", `{"domain":"bad.domain"}`, DeleteONTLEDSchedule, "invalid LED schedule domain"},
			{"ftp path", http.MethodPost, "/api/system/ont/usb/ftp", `{"enabled":true,"username":"ftpuser","port":21,"root_dir":"/root"}`, ApplyONTFTPServer, "/mnt/"},
			{"sftp client perm", http.MethodPost, "/api/system/ont/usb/sftp-client", `{"username":"u","root_dir":"/mnt/usb","permission":"admin"}`, SaveONTSFTPClient, "read_only or read_write"},
			{"public ip mask", http.MethodPost, "/api/system/ont/lan-public-ip", `{"enabled":true,"ip_address":"198.51.100.1","subnet_mask":"9.9.9.9"}`, SaveONTLANPublicIP, "subnet mask"},
			{"easymesh rssi", http.MethodPost, "/api/system/ont/easymesh", `{"rssi_threshold_2g":-10}`, ApplyONTEasyMesh, "-100 and -55"},
			{"ddns provider", http.MethodPost, "/api/system/ont/ddns", `{"wan_domain":"InternetGatewayDevice.WANDevice.1.WANConnectionDevice.1.WANPPPConnection.1","provider":"invalid"}`, SaveONTDDNS, "unsupported DDNS service provider"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				rec := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(rec)
				c.Request = httptest.NewRequest(tc.method, tc.target, strings.NewReader(tc.body))
				c.Request.Header.Set("Content-Type", "application/json")
				tc.handler(c)
				require.Equal(t, http.StatusBadRequest, rec.Code)
				assert.Contains(t, rec.Body.String(), tc.errPart)
			})
		}
	})
}
