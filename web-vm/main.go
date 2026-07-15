package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/rpc/jsonrpc"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type LoginArgs struct {
	Username string
	Password string
}

type LoginResponse struct {
	Success bool
	Message string
}

type EmptyArgs struct{}

type DashboardAsset struct {
	Filename    string
	ContentType string
	Data        []byte
}

type DashboardImagesReply struct {
	OK      bool
	Message string
	Items   []DashboardAsset
}

type DashboardPDFsReply struct {
	OK      bool
	Message string
	Items   []DashboardAsset
}

const (
	webAddr        = ":8080"
	authRPC        = "192.168.100.34:1234"
	fileRPC        = "192.168.100.35:2345"
	subscriberRPC  = "192.168.100.35:6666"
	memThresholdMB = 300
)

var (
	memoryHog [][]byte
	hogMutex  sync.Mutex
)

func main() {
	startMemoryPublisher(subscriberRPC)

	tmpl := template.Must(template.ParseGlob("template/*.html"))

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_ = tmpl.ExecuteTemplate(w, "login.html", nil)
	})

	http.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		_ = r.ParseForm()
		user := r.FormValue("username")
		pass := r.FormValue("password")

		client, err := jsonrpc.Dial("tcp", authRPC)
		if err != nil {
			log.Printf("Error connecting to Auth-VM: %v", err)
			http.Error(w, "Auth Service is unavailable", http.StatusBadGateway)
			return
		}
		defer client.Close()

		var reply LoginResponse
		if err := client.Call("AuthService.Login", &LoginArgs{
			Username: user,
			Password: pass,
		}, &reply); err != nil {
			log.Printf("Authentication RPC failed: %v", err)
			http.Error(w, "Authentication RPC failed", http.StatusInternalServerError)
			return
		}

		if reply.Success {
			http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
			return
		}

		http.Error(w, "Invalid credentials: "+reply.Message, http.StatusUnauthorized)
	})

	// dashboard

	http.HandleFunc("/dashboard", func(w http.ResponseWriter, r *http.Request) {
		_ = tmpl.ExecuteTemplate(w, "dashboard.html", nil)
	})

	http.HandleFunc("/img/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/img/")
		if id != "1" && id != "2" && id != "3" {
			http.NotFound(w, r)
			return
		}
		idx := int(id[0] - '1')

		client, err := jsonrpc.Dial("tcp", fileRPC)
		if err != nil {
			log.Printf("Error connecting to File-VM: %v", err)
			http.Error(w, "File Service is unavailable", http.StatusBadGateway)
			return
		}
		defer client.Close()

		var reply DashboardImagesReply
		if err := client.Call("FileService.GetDashboardImages", &EmptyArgs{}, &reply); err != nil || !reply.OK {
			log.Printf("GetDashboardImages failed: err=%v ok=%v msg=%s", err, reply.OK, reply.Message)
			http.Error(w, "Failed to retrieve images", http.StatusInternalServerError)
			return
		}
		if idx < 0 || idx >= len(reply.Items) {
			http.Error(w, "image not found", http.StatusNotFound)
			return
		}

		item := reply.Items[idx]
		ct := item.ContentType
		if ct == "" {
			ct = "image/png"
		}

		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(item.Data)
	})

	http.HandleFunc("/pdf/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/pdf/")
		if id != "1" && id != "2" {
			http.NotFound(w, r)
			return
		}
		idx := int(id[0] - '1')

		client, err := jsonrpc.Dial("tcp", fileRPC)
		if err != nil {
			log.Printf("Error connecting to File-VM: %v", err)
			http.Error(w, "File Service is unavailable", http.StatusBadGateway)
			return
		}
		defer client.Close()

		var reply DashboardPDFsReply
		if err := client.Call("FileService.GetDashboardPDFs", &EmptyArgs{}, &reply); err != nil || !reply.OK {
			log.Printf("GetDashboardPDFs failed: err=%v ok=%v msg=%s", err, reply.OK, reply.Message)
			http.Error(w, "Failed to retrieve PDFs", http.StatusInternalServerError)
			return
		}
		if idx < 0 || idx >= len(reply.Items) {
			http.Error(w, "pdf not found", http.StatusNotFound)
			return
		}

		item := reply.Items[idx]
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, item.Filename))
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(item.Data)
	})

	// memory consume
	http.HandleFunc("/consume-memory", func(w http.ResponseWriter, r *http.Request) {
		mbStr := r.URL.Query().Get("mb")
		if mbStr == "" {
			http.Error(w, "Parameter 'mb' is required", http.StatusBadRequest)
			return
		}

		mb, err := strconv.Atoi(mbStr)
		if err != nil || mb <= 0 {
			http.Error(w, "Invalid 'mb' value", http.StatusBadRequest)
			return
		}

		newSlice := make([]byte, mb*1024*1024)
		for i := 0; i < len(newSlice); i += 4096 {
			newSlice[i] = 1
		}

		hogMutex.Lock()
		memoryHog = append(memoryHog, newSlice)
		hogMutex.Unlock()

		log.Printf("[Memory] Consumed additional %d MB", mb)
		fmt.Fprintf(w, "Successfully consumed %d MB. Check subscriber for alerts if threshold is reached.\n", mb)
	})

	log.Printf("Web Server started on http://0.0.0.0%s\n", webAddr)
	log.Fatal(http.ListenAndServe(webAddr, nil))
}

// Publisher logic
func startMemoryPublisher(subscriberAddr string) {
	const interval = 2 * time.Second 
	const threshold = memThresholdMB * 1024 * 1024

	var alertSent uint32 = 0

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)

			currentMB := m.Alloc / 1024 / 1024
			log.Printf("[Memory Monitor] Current Alloc = %d MB", currentMB)

			if m.Alloc >= threshold {
				if atomic.CompareAndSwapUint32(&alertSent, 0, 1) {
					msg := fmt.Sprintf(
						"CRITICAL: Web-VM memory exceeded threshold! Current usage: %d MB, Threshold: %d MB",
						currentMB,
						memThresholdMB,
					)

					err := notifySubscriber(subscriberAddr, msg)
					if err != nil {
						log.Printf("[Publisher] Failed to notify subscriber: %v", err)
					} else {
						log.Printf("[Publisher] Alert sent successfully to subscriber")
					}
				}
			} else {
				atomic.StoreUint32(&alertSent, 0)
			}
		}
	}()
}

func notifySubscriber(addr, msg string) error {
	client, err := jsonrpc.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer client.Close()

	var reply string
	err = client.Call("AlertService.Notify", msg, &reply)
	if err != nil {
		return err
	}

	return nil
}
