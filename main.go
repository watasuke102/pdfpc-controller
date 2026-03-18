package main

import (
	"encoding/json"
	_ "embed"
	"flag"
	"fmt"
	"math"
	"net/http"
	"os"
	"os/exec"
	"strconv"
)

//go:embed index.html
var htmlContent string

func runDBus(action string) {
	cmd := exec.Command("dbus-send",
		"--type=method_call",
		"--session",
		"--dest=io.github.pdfpc",
		"/io/github/pdfpc",
		"io.github.pdfpc.TriggerAction",
		"string:"+action,
	)
	if err := cmd.Run(); err != nil {
		fmt.Printf("DBus error: %v\n", err)
	}
}

func clamp(v, min, max float64) float64 {
	return math.Max(min, math.Min(max, v))
}

func runDBusPointer(x, y float64) {
	movement := strconv.FormatFloat(x, 'f', -1, 64) + "," + strconv.FormatFloat(y, 'f', -1, 64)
	cmd := exec.Command("dbus-send",
		"--type=method_call",
		"--session",
		"--dest=io.github.pdfpc",
		"/io/github/pdfpc",
		"io.github.pdfpc.TriggerActionArg",
		"string:movePointer",
		"string:"+movement,
	)
	if err := cmd.Run(); err != nil {
		fmt.Printf("DBus pointer error: %v\n", err)
	}
}

func main() {
	var port int
	flag.IntVar(&port, "p", 8080, "port")
	flag.Parse()

	givenArgs := flag.Args()
	if len(givenArgs) < 1 {
		fmt.Println("Usage: pdfpc-controller [-p <port>] <pdf_path> [pdfpc options]")
		os.Exit(1)
	}
	args := append([]string{"-w", "both"}, givenArgs...)

	go func() {
		cmd := exec.Command("pdfpc", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Printf("pdfpc exited: %v\n", err)
		}
	}()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, htmlContent)
	})
	http.HandleFunc("/prev", func(w http.ResponseWriter, r *http.Request) {
		runDBus("prev")
		w.WriteHeader(http.StatusOK)
	})
	http.HandleFunc("/next", func(w http.ResponseWriter, r *http.Request) {
		runDBus("next")
		w.WriteHeader(http.StatusOK)
	})
	http.HandleFunc("/pointer", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var payload struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		if math.IsNaN(payload.X) || math.IsInf(payload.X, 0) || math.IsNaN(payload.Y) || math.IsInf(payload.Y, 0) {
			http.Error(w, "invalid x/y", http.StatusBadRequest)
			return
		}

		x := clamp(payload.X, -1, 1)
		y := clamp(payload.Y, -1, 1)
		runDBusPointer(x, y)
		w.WriteHeader(http.StatusOK)
	})

	port_str := fmt.Sprintf(":%d", port)
	fmt.Printf("Web server started at http://localhost%s\n", port_str)
	if err := http.ListenAndServe(port_str, nil); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
