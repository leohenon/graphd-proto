package daemon

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/leohenon/graphd/internal/protocol"
)

func (d *Daemon) handlePing(_ []byte) protocol.Response {
	return protocol.SuccessResponse(map[string]any{
		"version": Version,
		"uptime":  time.Since(d.startTime).String(),
		"root":    d.paths.Root,
	})
}

func (d *Daemon) handleSymbolsInFile(params []byte) protocol.Response {
	var p struct {
		File string `json:"file"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.File == "" {
		return protocol.ErrorResponse("params: {\"file\": \"path\"}")
	}
	nodes, err := d.store.SymbolsInFile(p.File)
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(nodes)
}

func (d *Daemon) handleFileImports(params []byte) protocol.Response {
	var p struct {
		File string `json:"file"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.File == "" {
		return protocol.ErrorResponse("params: {\"file\": \"path\"}")
	}
	nodes, err := d.store.FileImports(p.File)
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(nodes)
}

func (d *Daemon) handleImportersOf(params []byte) protocol.Response {
	var p struct {
		Module string `json:"module"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.Module == "" {
		return protocol.ErrorResponse("params: {\"module\": \"name\"}")
	}
	nodes, err := d.store.ImportersOf(p.Module)
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(nodes)
}

func (d *Daemon) handleSymbol(params []byte) protocol.Response {
	var p struct {
		Name  string `json:"name"`
		Fuzzy bool   `json:"fuzzy"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.Name == "" {
		return protocol.ErrorResponse("params: {\"name\": \"sym\", \"fuzzy\": false}")
	}
	nodes, err := d.store.SearchSymbol(p.Name, p.Fuzzy)
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(nodes)
}

func (d *Daemon) handleFiles(params []byte) protocol.Response {
	var p struct {
		Language string `json:"language"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &p); err != nil {
			return protocol.ErrorResponse("params: {\"language\": \"go\"}")
		}
	}
	nodes, err := d.store.ListFiles(p.Language)
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(nodes)
}

func (d *Daemon) handleNeighbors(params []byte) protocol.Response {
	var p struct {
		NodeID    int64  `json:"node_id"`
		EdgeKind  string `json:"edge_kind"`
		Direction string `json:"direction"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.NodeID == 0 {
		return protocol.ErrorResponse("params: {\"node_id\": 1}")
	}
	nodes, err := d.store.Neighbors(p.NodeID, p.EdgeKind, p.Direction)
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(nodes)
}

func (d *Daemon) handleIndexStatus(_ []byte) protocol.Response {
	info, err := d.store.IndexStatus()
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(info)
}

func (d *Daemon) handleReindex(_ []byte) protocol.Response {
	go func() {
		n, err := d.indexer.IndexAll(context.Background())
		if err != nil {
			log.Printf("reindex error: %v", err)
		} else {
			log.Printf("reindexed %d files", n)
		}
	}()
	return protocol.SuccessResponse(map[string]string{"status": "started"})
}

func (d *Daemon) handleTaskCreate(params []byte) protocol.Response {
	var p struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Priority    int    `json:"priority"`
		ParentID    string `json:"parent_id"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.Title == "" {
		return protocol.ErrorResponse("params: {\"title\": \"...\"}")
	}
	task, err := d.tasks.Create(p.Title, p.Description, p.Priority, p.ParentID)
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(task)
}

func (d *Daemon) handleTaskGet(params []byte) protocol.Response {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.ID == "" {
		return protocol.ErrorResponse("params: {\"id\": \"uuid\"}")
	}
	task, err := d.tasks.Get(p.ID)
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(task)
}

func (d *Daemon) handleTaskUpdate(params []byte) protocol.Response {
	var p struct {
		ID          string  `json:"id"`
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
		Priority    *int    `json:"priority"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.ID == "" {
		return protocol.ErrorResponse("params: {\"id\": \"uuid\", ...}")
	}
	task, err := d.tasks.Update(p.ID, p.Title, p.Description, p.Status, p.Priority)
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(task)
}

func (d *Daemon) handleTaskDelete(params []byte) protocol.Response {
	var p struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(params, &p); err != nil || p.ID == "" {
		return protocol.ErrorResponse("params: {\"id\": \"uuid\"}")
	}
	if err := d.tasks.Delete(p.ID); err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(map[string]string{"deleted": p.ID})
}

func (d *Daemon) handleTaskList(params []byte) protocol.Response {
	var p struct {
		Status string `json:"status"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &p); err != nil {
			return protocol.ErrorResponse("params: {\"status\": \"open\"}")
		}
	}
	tasks, err := d.tasks.List(p.Status)
	if err != nil {
		return protocol.ErrorResponse(err.Error())
	}
	return protocol.SuccessResponse(tasks)
}
