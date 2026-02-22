package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/leohenon/graphd/internal/client"
	"github.com/leohenon/graphd/internal/project"
	"github.com/spf13/cobra"
)

func main() {
	var rootDir string

	root := &cobra.Command{
		Use:   "graphctl",
		Short: "CLI client for graphd",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if rootDir == "" {
				wd, err := os.Getwd()
				if err != nil {
					return err
				}
				rootDir = wd
			}
			abs, err := filepath.Abs(rootDir)
			if err != nil {
				return err
			}
			rootDir = abs
			return nil
		},
	}

	root.PersistentFlags().StringVar(&rootDir, "root", "", "project root directory")

	getClient := func() *client.Client {
		paths := project.NewPaths(rootDir)
		return client.New(paths.Socket)
	}
	send := func(command string, params any) error {
		data, err := getClient().Send(command, params)
		if err != nil {
			return err
		}
		return printJSON(data)
	}

	root.AddCommand(&cobra.Command{
		Use:   "ping",
		Short: "Check if graphd is running",
		RunE: func(cmd *cobra.Command, args []string) error {
			return send("ping", nil)
		},
	})

	queryCmd := &cobra.Command{
		Use:   "query",
		Short: "Query the code graph",
	}

	queryCmd.AddCommand(&cobra.Command{
		Use:   "symbols <file>",
		Short: "List symbols in a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return send("query.symbols_in_file", map[string]string{"file": "file:" + args[0]})
		},
	})

	queryCmd.AddCommand(&cobra.Command{
		Use:   "imports <file>",
		Short: "Show what a file imports",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return send("query.file_imports", map[string]string{"file": "file:" + args[0]})
		},
	})

	queryCmd.AddCommand(&cobra.Command{
		Use:   "importers <module>",
		Short: "Show files that import a module",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return send("query.importers_of", map[string]string{"module": "module:" + args[0]})
		},
	})

	var fuzzy bool
	symbolCmd := &cobra.Command{
		Use:   "symbol <name>",
		Short: "Look up a symbol by name",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return send("query.symbol", map[string]any{"name": args[0], "fuzzy": fuzzy})
		},
	}
	symbolCmd.Flags().BoolVar(&fuzzy, "fuzzy", false, "fuzzy match")
	queryCmd.AddCommand(symbolCmd)

	var language string
	filesCmd := &cobra.Command{
		Use:   "files",
		Short: "List indexed files",
		RunE: func(cmd *cobra.Command, args []string) error {
			params := map[string]string{}
			if language != "" {
				params["language"] = language
			}
			return send("query.files", params)
		},
	}
	filesCmd.Flags().StringVar(&language, "language", "", "filter by language")
	queryCmd.AddCommand(filesCmd)

	queryCmd.AddCommand(&cobra.Command{
		Use:   "neighbors <node_id>",
		Short: "Show neighbors of a node",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			nodeID, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid node id %q", args[0])
			}
			return send("query.neighbors", map[string]any{"node_id": nodeID})
		},
	})

	root.AddCommand(queryCmd)

	indexCmd := &cobra.Command{
		Use:   "index",
		Short: "Index operations",
	}

	indexCmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show indexing status",
		RunE: func(cmd *cobra.Command, args []string) error {
			return send("index.status", nil)
		},
	})

	indexCmd.AddCommand(&cobra.Command{
		Use:   "reindex",
		Short: "Force a full re-index",
		RunE: func(cmd *cobra.Command, args []string) error {
			return send("index.reindex", nil)
		},
	})

	root.AddCommand(indexCmd)

	taskCmd := &cobra.Command{
		Use:   "task",
		Short: "Task management",
	}

	taskCmd.AddCommand(&cobra.Command{
		Use:   "create <title> [description]",
		Short: "Create a new task",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			params := map[string]string{"title": args[0]}
			if len(args) > 1 {
				params["description"] = strings.Join(args[1:], " ")
			}
			return send("task.create", params)
		},
	})

	taskCmd.AddCommand(&cobra.Command{
		Use:   "get <id>",
		Short: "Get a task by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return send("task.get", map[string]string{"id": args[0]})
		},
	})

	var updateTitle string
	var updateDescription string
	var updateStatus string
	var updatePriority int
	updateCmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			params := map[string]any{"id": args[0]}
			hasUpdate := false
			if cmd.Flags().Changed("title") {
				params["title"] = updateTitle
				hasUpdate = true
			}
			if cmd.Flags().Changed("description") {
				params["description"] = updateDescription
				hasUpdate = true
			}
			if cmd.Flags().Changed("status") {
				params["status"] = updateStatus
				hasUpdate = true
			}
			if cmd.Flags().Changed("priority") {
				params["priority"] = updatePriority
				hasUpdate = true
			}
			if !hasUpdate {
				return fmt.Errorf("provide at least one field to update")
			}
			return send("task.update", params)
		},
	}
	updateCmd.Flags().StringVar(&updateTitle, "title", "", "new title")
	updateCmd.Flags().StringVar(&updateDescription, "description", "", "new description")
	updateCmd.Flags().StringVar(&updateStatus, "status", "", "new status")
	updateCmd.Flags().IntVar(&updatePriority, "priority", 0, "new priority")
	taskCmd.AddCommand(updateCmd)

	var statusFilter string
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List tasks",
		RunE: func(cmd *cobra.Command, args []string) error {
			params := map[string]string{}
			if statusFilter != "" {
				params["status"] = statusFilter
			}
			return send("task.list", params)
		},
	}
	listCmd.Flags().StringVar(&statusFilter, "status", "", "filter by status")
	taskCmd.AddCommand(listCmd)

	taskCmd.AddCommand(&cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return send("task.delete", map[string]string{"id": args[0]})
		},
	})

	root.AddCommand(taskCmd)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func printJSON(data json.RawMessage) error {
	var out any
	if len(data) == 0 {
		out = map[string]any{}
	} else if err := json.Unmarshal(data, &out); err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
