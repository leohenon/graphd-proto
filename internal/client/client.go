package client

import (
	"encoding/json"
	"fmt"
	"net"

	"github.com/leohenon/graphd/internal/protocol"
)

type Client struct {
	socketPath string
}

func New(socketPath string) *Client {
	return &Client{socketPath: socketPath}
}

func (c *Client) connect() (net.Conn, error) {
	return net.Dial("unix", c.socketPath)
}

func (c *Client) Send(command string, params any) (json.RawMessage, error) {
	conn, err := c.connect()
	if err != nil {
		return nil, fmt.Errorf("connect: %w (is graphd running?)", err)
	}
	defer conn.Close()

	var rawParams json.RawMessage
	if params != nil {
		rawParams, err = json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("marshal params: %w", err)
		}
	}

	req := protocol.Request{
		Command: command,
		Params:  rawParams,
	}
	if err := protocol.WriteMessage(conn, req); err != nil {
		return nil, fmt.Errorf("write: %w", err)
	}

	var resp protocol.Response
	if err := protocol.ReadMessage(conn, &resp); err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	if !resp.OK {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.Data, nil
}
