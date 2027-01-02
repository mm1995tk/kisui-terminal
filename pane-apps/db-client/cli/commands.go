package cli

import (
	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// Command is "kisui db" and the commands under it.
var Command = subcommand.Command{
	Name: "db",
	Sub: []subcommand.Command{
		{
			Name: "connections",
			Args: "[--json]",
			Help: dict.Dict.HelpDBConnections,
			Run:  runDBConnections,
			Sub:  nil,
		},
		{
			Name: "schema",
			Args: "[--variant <variant>] [--json] <connection> [<table>]",
			Help: dict.Dict.HelpDBSchema,
			Run:  runDBSchema,
			Sub:  nil,
		},
		{
			Name: "query",
			Args: "[--variant <variant>] [--max-rows <n>] [--json] <connection> <sql|->",
			Help: dict.Dict.HelpDBQuery,
			Run:  runDBQuery,
			Sub:  nil,
		},
		{
			Name: "propose",
			Args: "[--variant <variant>] <connection> <sql|->",
			Help: dict.Dict.HelpDBPropose,
			Run:  runDBPropose,
			Sub:  nil,
		},
		{
			Name: "open",
			Args: "[--variant <variant>] [--workspace <name|id>] <connection>",
			Help: dict.Dict.HelpDBOpen,
			Run:  runDBOpen,
			Sub:  nil,
		},
		{
			Name: "refresh",
			Args: "<tab>",
			Help: dict.Dict.HelpDBRefresh,
			Run:  runDBRefresh,
			Sub:  nil,
		},
		{
			Name: "export",
			Args: "<tab> --format csv|tsv|json [--out <file>]",
			Help: dict.Dict.HelpDBExport,
			Run:  runDBExport,
			Sub:  nil,
		},
		{
			Name: "history",
			Args: "[--json] <tab>",
			Help: dict.Dict.HelpDBHistory,
			Run:  runDBHistory,
			Sub:  nil,
		},
		{
			Name: "page",
			Args: "<tab> --next|--prev",
			Help: dict.Dict.HelpDBPage,
			Run:  runDBPage,
			Sub:  nil,
		},
		{
			Name: "view",
			Args: "<tab> data|structure",
			Help: dict.Dict.HelpDBView,
			Run:  runDBView,
			Sub:  nil,
		},
		{
			Name: "result",
			Args: "<tab> --next|--prev|--close",
			Help: dict.Dict.HelpDBResult,
			Run:  runDBResult,
			Sub:  nil,
		},
		{
			Name: "elevate-end",
			Args: "<tab>",
			Help: dict.Dict.HelpDBElevateEnd,
			Run:  runDBElevateEnd,
			Sub:  nil,
		},
	},
	Args: "",
	Help: nil,
	Run:  nil,
}
