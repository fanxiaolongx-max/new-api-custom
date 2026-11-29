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
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func GetONTMonitorHistory(c *gin.Context) {
	if !common.IsMasterNode {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "ONT monitoring is available on the primary node only"})
		return
	}
	hours, err := strconv.Atoi(c.DefaultQuery("hours", "24"))
	if err != nil || (hours != 1 && hours != 6 && hours != 24 && hours != 168 && hours != 720) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ONT history window"})
		return
	}
	history, err := service.GetONTHistory(hours)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "Unable to read ONT history"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": history})
}

func GetONTMonitor(c *gin.Context) {
	if !common.IsMasterNode {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "ONT monitoring is available on the primary node only"})
		return
	}
	view, err := service.GetONTOverview()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "Unable to load ONT settings; check the database and deployment secret"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": view})
}

func UpdateONTMonitor(c *gin.Context) {
	if !common.IsMasterNode {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "Configure ONT monitoring on the primary node"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var input service.ONTConfigInput
	if err := common.DecodeJson(c.Request.Body, &input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ONT settings"})
		return
	}
	if err := service.SaveONTConfig(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func RefreshONTMonitor(c *gin.Context) {
	if !common.IsMasterNode {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "Refresh ONT monitoring on the primary node"})
		return
	}
	if err := service.QueueONTRefresh(); err != nil {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"success": true})
}

func decodeONTActionBody(c *gin.Context, dst any) bool {
	if !common.IsMasterNode {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "ONT actions are available on the primary node only"})
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	if err := common.DecodeJson(c.Request.Body, dst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ONT request payload"})
		return false
	}
	return true
}

func GetONTCollectStatus(c *gin.Context) {
	if !common.IsMasterNode {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "ONT monitoring is available on the primary node only"})
		return
	}
	st, err := service.GetONTCollectStatus()
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": st})
}

func StartONTCollect(c *gin.Context) {
	if !common.IsMasterNode {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "ONT actions are available on the primary node only"})
		return
	}
	st, err := service.TriggerONTCollect()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": st})
}

func DownloadONTCollect(c *gin.Context) {
	if !common.IsMasterNode {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "message": "ONT actions are available on the primary node only"})
		return
	}
	err := service.DownloadONTCollectArchive(c.Request.Context(), func(contentType, filename string, reader io.Reader) error {
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		c.Header("Content-Type", contentType)
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		c.Status(http.StatusOK)
		_, copyErr := io.Copy(c.Writer, reader)
		return copyErr
	})
	if err != nil && !c.Writer.Written() {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
	}
}

func RefreshONTSection(c *gin.Context) {
	var input struct {
		Section string `json:"section"`
	}
	if !decodeONTActionBody(c, &input) {
		return
	}
	features, err := service.RefreshONTSection(input.Section)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": features})
}

func UpdateONTDeviceAlias(c *gin.Context) {
	var input struct {
		Alias string `json:"alias"`
	}
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.UpdateONTDeviceAlias(input.Alias)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func ApplyONTMirrorPort(c *gin.Context) {
	var input service.ONTMirrorPortInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.ApplyONTMirrorPort(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func ApplyONTRemoteMirror(c *gin.Context) {
	var input service.ONTRemoteMirrorInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.ApplyONTRemoteMirror(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func ApplyONTChunkedCapture(c *gin.Context) {
	var input service.ONTChunkedCaptureInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.ApplyONTChunkedCapture(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func ApplyONTLEDMode(c *gin.Context) {
	var input service.ONTLEDModeInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.ApplyONTLEDMode(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func SaveONTLEDSchedule(c *gin.Context) {
	var input service.ONTLEDScheduleInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.SaveONTLEDSchedule(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func DeleteONTLEDSchedule(c *gin.Context) {
	var input struct {
		Domain string `json:"domain"`
	}
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.DeleteONTLEDSchedule(input.Domain)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func ApplyONTFTPServer(c *gin.Context) {
	var input service.ONTFTPServerInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.ApplyONTFTPServer(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func ApplyONTSFTPServer(c *gin.Context) {
	var input service.ONTSFTPServerInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.ApplyONTSFTPServer(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func SaveONTSFTPClient(c *gin.Context) {
	var input service.ONTSFTPClientInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.SaveONTSFTPClient(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func DeleteONTSFTPClient(c *gin.Context) {
	var input struct {
		Domain string `json:"domain"`
	}
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.DeleteONTSFTPClient(input.Domain)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func ApplyONTDLNA(c *gin.Context) {
	var input service.ONTDLNAInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.ApplyONTDLNA(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func DeleteONTDLNADirectory(c *gin.Context) {
	var input struct {
		Domain string `json:"domain"`
	}
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.DeleteONTDLNADirectory(input.Domain)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func SaveONTLANPublicIP(c *gin.Context) {
	var input service.ONTLANPublicIPInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.SaveONTLANPublicIP(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func DeleteONTLANPublicIP(c *gin.Context) {
	var input struct {
		Domain string `json:"domain"`
	}
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.DeleteONTLANPublicIP(input.Domain)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func ApplyONTEasyMesh(c *gin.Context) {
	var input service.ONTEasyMeshInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.ApplyONTEasyMesh(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func SaveONTDDNS(c *gin.Context) {
	var input service.ONTDDNSInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.SaveONTDDNS(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func DeleteONTDDNS(c *gin.Context) {
	var input struct {
		Domain string `json:"domain"`
	}
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.DeleteONTDDNS(input.Domain)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func ApplyONTUPnP(c *gin.Context) {
	var input struct {
		Enabled bool `json:"enabled"`
	}
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.ApplyONTUPnP(input.Enabled)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func ApplyONTDoS(c *gin.Context) {
	var input service.ONTDoSInput
	if !decodeONTActionBody(c, &input) {
		return
	}
	data, err := service.ApplyONTDoS(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}
