package mcp

// allTools is every tool the server knows, in the order it offers them.
var allTools = []tool{
	{
		name:        "list_machines",
		description: "List the machines stratum manages, with the origin each one comes from and the verbs that origin supports.",
		annotations: annotations(true, false, false),
		schema:      objectSchema(map[string]any{}, nil),
		output: objectSchema(map[string]any{
			"machines": map[string]any{
				"type":        "array",
				"description": "The machines in scope, in name order.",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name":    stringField("The machine name."),
						"origin":  stringField("The origin instance and type the machine comes from."),
						"address": stringField("The address the machine is reached at."),
						"verbs": map[string]any{
							"type":        "array",
							"description": "The verbs the machine's origin supports.",
							"items":       map[string]any{"type": "string"},
						},
					},
				},
			},
		}, []string{"machines"}),
		run: runListMachines,
	},
	{
		name:        "exec_command",
		description: "Run a command on one machine and return its stdout, its stderr and its exit code. The command runs through a login shell, so a tool a component installed is on PATH.",
		verb:        "exec",
		annotations: annotations(false, true, true),
		schema: objectSchema(map[string]any{
			"host": stringProperty("The machine to run the command on."),
			"command": map[string]any{
				"description": "The command: a string to run through the remote shell, or an array of words to run without one.",
				"oneOf": []any{
					map[string]any{"type": "string"},
					map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
			},
			"cwd": stringProperty("The working directory to run the command in."),
			"timeout_seconds": map[string]any{
				"type":        "number",
				"description": "How long the command may run, in seconds. It defaults to 120 and is capped at 600.",
			},
		}, []string{"host", "command"}),
		output: objectSchema(map[string]any{
			"stdout":    stringField("The command's standard output."),
			"stderr":    stringField("The command's standard error."),
			"exit_code": integerField("The command's exit code."),
			"timed_out": booleanField("Whether the command ran out of time."),
			"truncated": booleanField("Whether either stream was cut short."),
		}, []string{"stdout", "stderr", "exit_code", "timed_out", "truncated"}),
		run: runExecCommand,
	},
	{
		name:        "read_file",
		description: "Read a text file from one machine. The answer holds at most 256 KiB of the file and says so when it trims it. A binary file is refused.",
		verb:        "pull",
		annotations: annotations(true, false, true),
		schema: objectSchema(map[string]any{
			"host": stringProperty("The machine to read the file from."),
			"path": stringProperty("The path of the file on the machine."),
		}, []string{"host", "path"}),
		output: objectSchema(map[string]any{
			"path":      stringField("The path of the file that was read."),
			"content":   stringField("The text of the file, trimmed to the read limit."),
			"bytes":     integerField("How many bytes the file holds."),
			"truncated": booleanField("Whether the file was longer than the read limit."),
		}, []string{"path", "content", "bytes", "truncated"}),
		run: runReadFile,
	},
	{
		name:        "write_file",
		description: "Write a text file on one machine. The file is written without the executable bit: a file that has to run is written by a command, not by this tool.",
		verb:        "push",
		annotations: annotations(false, true, true),
		schema: objectSchema(map[string]any{
			"host":    stringProperty("The machine to write the file on."),
			"path":    stringProperty("The path of the file on the machine."),
			"content": stringProperty("The text to write. It must be UTF-8."),
		}, []string{"host", "path", "content"}),
		output: objectSchema(map[string]any{
			"path":          stringField("The path of the file that was written."),
			"host":          stringField("The machine the file was written on."),
			"bytes_written": integerField("How many bytes were written."),
		}, []string{"path", "host", "bytes_written"}),
		run: runWriteFile,
	},
	{
		name:        "port_url",
		description: "Give the public URL of one published port on a machine.",
		verb:        "url",
		annotations: annotations(false, false, true),
		schema: objectSchema(map[string]any{
			"host": stringProperty("The machine the port is published on."),
			"port": stringProperty("The port to publish."),
		}, []string{"host", "port"}),
		output: objectSchema(map[string]any{
			"host": stringField("The machine the port is published on."),
			"url":  stringField("The public URL of the port."),
		}, []string{"host", "url"}),
		run: runPortURL,
	},
	{
		name:        "start_machine",
		description: "Start one machine. The machine is named: a call that reached the whole fleet would change machines the client never picked.",
		verb:        "start",
		annotations: annotations(false, false, true),
		schema: objectSchema(map[string]any{
			"host": stringProperty("The one machine to start."),
		}, []string{"host"}),
		output: objectSchema(map[string]any{
			"host":   stringField("The machine the start was asked for."),
			"status": stringField("What the start did."),
		}, []string{"host", "status"}),
		run: runStartMachine,
	},
	{
		name:        "stop_machine",
		description: "Stop one machine. The machine is named: a call that reached the whole fleet would change machines the client never picked.",
		verb:        "stop",
		annotations: annotations(false, true, true),
		schema: objectSchema(map[string]any{
			"host": stringProperty("The one machine to stop."),
		}, []string{"host"}),
		output: objectSchema(map[string]any{
			"host":   stringField("The machine the stop was asked for."),
			"status": stringField("What the stop did."),
		}, []string{"host", "status"}),
		run: runStopMachine,
	},
}
