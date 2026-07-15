package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type UploadArgs struct {
	Filename string
	Data     []byte
}

type UploadReply struct {
	OK         bool
	Message    string
	ID         string
	StoredName string
}

type DownloadArgs struct {
	ID string
}

type DownloadReply struct {
	OK       bool
	Message  string
	Filename string
	Data     []byte
}

type EmptyArgs struct{}

type DefaultImageReply struct {
	OK       bool
	Message  string
	Filename string
	Data     []byte
}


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

type FileService struct {
	filesDir  string
	imagesDir string

	mu      sync.RWMutex
	idToRel map[string]string
}

func randomID(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func sanitizeFilename(name string) string {
	base := filepath.Base(name)
	base = strings.TrimSpace(base)
	base = strings.ReplaceAll(base, "\x00", "")
	if base == "." || base == string(filepath.Separator) || base == "" {
		return "file"
	}
	return base
}

func ensureDir(path string) error {
	return os.MkdirAll(path, 0o755)
}

func guessContentTypeByExt(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".pdf":
		return "application/pdf"
	default:
		return "application/octet-stream"
	}
}

func (s *FileService) store(kind string, args *UploadArgs, reply *UploadReply) error {
	if args == nil || reply == nil {
		return errors.New("nil args/reply")
	}
	if len(args.Data) == 0 {
		reply.OK = false
		reply.Message = "empty data"
		return errors.New("empty data")
	}

	id, err := randomID(16)
	if err != nil {
		reply.OK = false
		reply.Message = "cannot generate id"
		return err
	}

	orig := sanitizeFilename(args.Filename)
	stored := fmt.Sprintf("%d_%s", time.Now().UnixNano(), orig)

	var dir string
	var relPrefix string
	switch kind {
	case "file":
		dir = s.filesDir
		relPrefix = "f"
	case "image":
		dir = s.imagesDir
		relPrefix = "i"
	default:
		return errors.New("unknown kind")
	}

	if err := ensureDir(dir); err != nil {
		reply.OK = false
		reply.Message = "cannot create storage dir"
		return err
	}

	fullPath := filepath.Join(dir, stored)

	if err := os.WriteFile(fullPath, args.Data, 0o644); err != nil {
		reply.OK = false
		reply.Message = "cannot write file"
		return err
	}

	s.mu.Lock()
	s.idToRel[id] = relPrefix + "/" + stored
	s.mu.Unlock()

	reply.OK = true
	reply.Message = "stored"
	reply.ID = id
	reply.StoredName = stored
	return nil
}

func (s *FileService) load(kind string, args *DownloadArgs, reply *DownloadReply) error {
	if args == nil || reply == nil {
		return errors.New("nil args/reply")
	}
	if strings.TrimSpace(args.ID) == "" {
		reply.OK = false
		reply.Message = "empty id"
		return errors.New("empty id")
	}

	s.mu.RLock()
	rel, ok := s.idToRel[args.ID]
	s.mu.RUnlock()

	if !ok {
		reply.OK = false
		reply.Message = "id not found"
		return errors.New("id not found")
	}

	parts := strings.SplitN(rel, "/", 2)
	if len(parts) != 2 {
		reply.OK = false
		reply.Message = "bad index"
		return errors.New("bad index")
	}

	prefix := parts[0]
	name := parts[1]

	var dir string
	switch prefix {
	case "f":
		dir = s.filesDir
	case "i":
		dir = s.imagesDir
	default:
		reply.OK = false
		reply.Message = "bad prefix"
		return errors.New("bad prefix")
	}

	fullPath := filepath.Join(dir, name)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		reply.OK = false
		reply.Message = "cannot read file"
		return err
	}

	reply.OK = true
	reply.Message = "ok"
	reply.Filename = name
	reply.Data = data
	return nil
}

// RPC methods

func (s *FileService) UploadFile(args *UploadArgs, reply *UploadReply) error {
	return s.store("file", args, reply)
}

func (s *FileService) DownloadFile(args *DownloadArgs, reply *DownloadReply) error {
	return s.load("file", args, reply)
}

func (s *FileService) UploadImage(args *UploadArgs, reply *UploadReply) error {
	return s.store("image", args, reply)
}

func (s *FileService) DownloadImage(args *DownloadArgs, reply *DownloadReply) error {
	return s.load("image", args, reply)
}


// dashboard files

func (s *FileService) GetDashboardImages(args *EmptyArgs, reply *DashboardImagesReply) error {
	if reply == nil {
		return errors.New("nil reply")
	}

	names := []string{"image1.png", "image2.png", "image3.png"}

	items := make([]DashboardAsset, 0, len(names))
	for _, name := range names {
		p := filepath.Join(s.imagesDir, name)
		data, err := os.ReadFile(p)
		if err != nil {
			reply.OK = false
			reply.Message = "cannot read image: " + name + " err=" + err.Error()
			return err
		}
		items = append(items, DashboardAsset{
			Filename:    name,
			ContentType: guessContentTypeByExt(name),
			Data:        data,
		})
	}

	reply.OK = true
	reply.Message = "ok"
	reply.Items = items
	return nil
}


func (s *FileService) GetDashboardPDFs(args *EmptyArgs, reply *DashboardPDFsReply) error {
	if reply == nil {
		return errors.New("nil reply")
	}

	names := []string{"doc1.pdf", "doc2.pdf"}

	items := make([]DashboardAsset, 0, len(names))
	for _, name := range names {
		p := filepath.Join(s.filesDir, name)
		data, err := os.ReadFile(p)
		if err != nil {
			reply.OK = false
			reply.Message = "cannot read pdf: " + name + " err=" + err.Error()
			return err
		}
		items = append(items, DashboardAsset{
			Filename:    name,
			ContentType: "application/pdf",
			Data:        data,
		})
	}

	reply.OK = true
	reply.Message = "ok"
	reply.Items = items
	return nil
}


func main() {
	svc := &FileService{
		filesDir:  "./files",
		imagesDir: "./images",
		idToRel:   make(map[string]string),
	}

	if err := ensureDir("./files"); err != nil {
		log.Fatal(err)
	}
	if err := ensureDir("./images"); err != nil {
		log.Fatal(err)
	}

	if err := rpc.RegisterName("FileService", svc); err != nil {
		log.Fatal("RPC register error:", err)
	}

	addr := ":2345"
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal("listen error:", err)
	}

	log.Println("File Service running on", addr)
	log.Println("Images dir:", svc.imagesDir, "Files dir:", svc.filesDir)
	log.Println("Dashboard images expected:", filepath.Join(svc.imagesDir, "image1.png"), filepath.Join(svc.imagesDir, "image2.png"), filepath.Join(svc.imagesDir, "image3.png"))
	log.Println("Dashboard pdfs expected:", filepath.Join(svc.filesDir, "doc1.pdf"), filepath.Join(svc.filesDir, "doc2.pdf"))

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("accept error:", err)
			continue
		}
		go func(c net.Conn) {
			defer c.Close()
			rpc.ServeCodec(jsonrpc.NewServerCodec(c))
		}(conn)
	}
}
