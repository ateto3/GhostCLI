package plugin

import (
	"testing"
)

func TestRuntime_LoadPlugin(t *testing.T) {
	rt := NewRuntime()
	script := `
        local plugin = {
            name = "Test Plugin",
            version = "1.0",
            author = "Test",
            description = "Test"
        }
        function plugin.on_request(request)
            return request
        end
        return plugin
    `
	err := rt.LoadPlugin(script)
	if err != nil {
		t.Fatalf("LoadPlugin failed: %v", err)
	}
	if len(rt.ListPlugins()) != 1 {
		t.Error("Plugin not registered")
	}
}
