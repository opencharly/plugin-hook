// Command serve runs the plugin as a process of its own, on the descriptors core hands it.
package main

import (
	"github.com/opencharly/plugin-hook"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(hook.NewServer()) }
