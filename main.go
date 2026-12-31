package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type pingRequest struct {
	Host string `json:"host"`
	Count int `json:"count"`
}

type pingResponse struct {
	Host string `json:"host"`
	Platform string `json:"platform"`
	Success bool `json:"success"`
	Output string `json:"output"`
	Duration string `json:"duration"`
	Error string `json:"error,omitempty"`
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Gunakan metode POST.", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var req pingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Data permintaan tidak valid.", http.StatusBadRequest)
		return
	}

	host := strings.TrimSpace(req.Host)
	ip := net.ParseIP(host)
	if ip == nil || ip.To4() == nil {
		http.Error(w, "Masukkan alamat IPv4 yang valid (contoh: 1.1.1.1).", http.StatusBadRequest)
		return
	}
	count := req.Count
	if count < 1 || count > 10 {
		count = 4
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "ping", "-4", "-n", fmt.Sprint(count), "-w", "1000", host)
	} else if runtime.GOOS == "linux" {
		cmd = exec.CommandContext(ctx, "ping", "-4", "-c", fmt.Sprint(count), "-W", "1", host)
	} else {
		http.Error(w, "Platform ini belum didukung. Gunakan Windows atau Linux.", http.StatusNotImplemented)
		return
	}

	start := time.Now()
	out, err := cmd.CombinedOutput()
	elapsed := time.Since(start).Round(time.Millisecond)

	result := pingResponse{
		Host: host, Platform: runtime.GOOS,
		Success: err == nil, Output: strings.TrimSpace(string(out)),
		Duration: elapsed.String(),
	}
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			result.Error = "Pengujian melewati batas waktu."
		} else {
			result.Error = "Host tidak merespons atau perintah ping tidak tersedia."
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(result)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/ping", pingHandler)
	mux.Handle("/", http.FileServer(http.Dir("static")))

	addr := "127.0.0.1:8080"
	fmt.Printf("NetProbe Web berjalan di http://%s\n", addr)
	fmt.Println("Tekan Ctrl+C untuk menghentikan server.")
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Fprintln(os.Stderr, "Server error:", err)
		os.Exit(1)
	}
}
