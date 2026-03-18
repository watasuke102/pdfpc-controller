package main

import (
	_ "embed"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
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

	port_str := fmt.Sprintf(":%d", port)
	fmt.Printf("Web server started at http://localhost%s\n", port_str)
	if err := http.ListenAndServe(port_str, nil); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
