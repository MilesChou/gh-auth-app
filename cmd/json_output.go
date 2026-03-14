package cmd

import (
	"encoding/json"
	"fmt"
	"os"
)

type Event struct {
	Event   string         `json:"event"`
	Action  string         `json:"action"`
	Params  map[string]string `json:"params,omitempty"`
	Message string         `json:"message,omitempty"`
	Result  any            `json:"result,omitempty"`
	Error   string         `json:"error,omitempty"`
}

func emitEvent(evt Event) {
	if !jsonOutput {
		switch evt.Event {
		case "pending":
			fmt.Fprintf(os.Stderr, "⏳ %s\n", evt.Message)
		case "confirmed":
			fmt.Fprintf(os.Stderr, "✅ %s\n", evt.Message)
		case "success":
			fmt.Fprintf(os.Stderr, "🎉 %s\n", evt.Message)
		case "cancelled":
			fmt.Fprintf(os.Stderr, "❌ %s\n", evt.Message)
		case "timeout":
			fmt.Fprintf(os.Stderr, "⏱ %s\n", evt.Message)
		case "error":
			fmt.Fprintf(os.Stderr, "💥 %s\n", evt.Message)
		default:
			fmt.Fprintf(os.Stderr, "%s\n", evt.Message)
		}
		return
	}

	data, _ := json.Marshal(evt)
	fmt.Println(string(data))
}
