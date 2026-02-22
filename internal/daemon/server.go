package daemon

import (
	"net"

	"github.com/leohenon/graphd/internal/protocol"
)

func (d *Daemon) serve(conn net.Conn) {
	defer conn.Close()

	var req protocol.Request
	if err := protocol.ReadMessage(conn, &req); err != nil {
		return
	}

	handler, ok := d.handlers()[req.Command]
	if !ok {
		protocol.WriteMessage(conn, protocol.ErrorResponse("unknown command: "+req.Command))
		return
	}

	resp := handler(req.Params)
	protocol.WriteMessage(conn, resp)
}

type handlerFunc func(params []byte) protocol.Response

func (d *Daemon) handlers() map[string]handlerFunc {
	return map[string]handlerFunc{
		"ping":                  d.handlePing,
		"query.symbols_in_file": d.handleSymbolsInFile,
		"query.file_imports":    d.handleFileImports,
		"query.importers_of":    d.handleImportersOf,
		"query.symbol":          d.handleSymbol,
		"query.files":           d.handleFiles,
		"query.neighbors":       d.handleNeighbors,
		"index.status":          d.handleIndexStatus,
		"index.reindex":         d.handleReindex,
		"task.create":           d.handleTaskCreate,
		"task.get":              d.handleTaskGet,
		"task.update":           d.handleTaskUpdate,
		"task.delete":           d.handleTaskDelete,
		"task.list":             d.handleTaskList,
	}
}
