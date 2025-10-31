// This program takes the structured log output and makes it readable.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

var service string

func init() {
	flag.StringVar(&service, "service", "", "filter which service to see")
	signal.Ignore(syscall.SIGINT)
}

func main() {
	flag.Parse()
	var b strings.Builder

	service := strings.ToLower(service)

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		s := scanner.Text()

		m := make(map[string]any)
		err := json.Unmarshal([]byte(s), &m)
		if err != nil {
			if service == "" {
				fmt.Println(s)
			}
			continue
		}

		// If a service filter was provided, check.
		if service != "" {
			if svc, ok := m["service"].(string); !ok || strings.ToLower(svc) != service {
				continue
			}
		}

		// Always have a trace_id present in the logs for request tracking.
		traceID := "00000000-0000-0000-0000-000000000000"
		if v, ok := m["trace_id"]; ok {
			traceID = fmt.Sprintf("%v", v)
		}

		// Format timestamp to be more readable
		timestamp := getFormattedTime(m["timestamp"])

		// Build out the known portions of the log in the order we want them.
		// Format: SERVICE: TIME: LEVEL: TRACE_ID: MSG: [additional fields]
		b.Reset()
		b.WriteString(fmt.Sprintf("%s: %s: %s: %s: %s: ",
			getStringValue(m, "service"),
			timestamp,
			getStringValue(m, "level"),
			traceID,
			getStringValue(m, "msg"),
		))

		// Add the rest of the keys ignoring the ones we already added.
		for k, v := range m {
			switch k {
			case "service", "timestamp", "level", "trace_id", "msg":
				continue
			}

			// Format key[value] pairs for better readability
			b.WriteString(fmt.Sprintf("%s[%v]: ", k, v))
		}

		// Write the new log format, removing the last ": "
		out := b.String()
		if len(out) > 2 {
			fmt.Println(out[:len(out)-2])
		} else {
			fmt.Println(out)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Println(err)
	}
}

// getStringValue safely extracts string values from the map
func getStringValue(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		return fmt.Sprintf("%v", v)
	}
	return "unknown"
}

// getFormattedTime formats the timestamp to be more readable
func getFormattedTime(timeValue any) string {
	if timeValue == nil {
		return time.Now().Format("15:04:05")
	}

	timeStr := fmt.Sprintf("%v", timeValue)

	// Try to parse the timestamp and format it nicely
	if t, err := time.Parse(time.RFC3339Nano, timeStr); err == nil {
		return t.Format("15:04:05.000")
	}

	// If parsing fails, just return the original
	return timeStr
}
