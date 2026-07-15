# File-VM (File & Dashboard Asset Service)

## Overview
`file-vm` is responsible for serving and storing binary assets (files/images) and providing dashboard content to Web-VM via **JSON-RPC**.

In the current project, it provides:
- 3 dashboard images from `./images`
- 2 dashboard PDFs from `./files`

## Responsibilities
- (Optional) upload/download file APIs
- (Optional) upload/download image APIs
- Provide dashboard assets (images + PDFs) for the Web-VM

## Tech Stack
- Go `net/rpc` with **`net/rpc/jsonrpc`**
- Local filesystem storage:
  - `./files` for PDFs / documents
  - `./images` for images

## Network / Port
- JSON-RPC server listens on: `:2345`

## Project Structure (typical)
file-vm/
    main.go
    files/
        doc1.pdf
        doc2.pdf
    images/
        image1.png
        image2.png
        image3.png

        
## Required Dashboard Files
Make sure these exist on File-VM:
- `./images/image1.png`
- `./images/image2.png`
- `./images/image3.png`
- `./files/doc1.pdf`
- `./files/doc2.pdf`

Otherwise Web-VM endpoints like `/img/1` or `/pdf/1` will fail.

## RPC API
### Types
```go
type EmptyArgs struct{}

type DashboardAsset struct {
  Filename    string
  ContentType string
  Data        []byte
}

Method: FileService.GetDashboardImages
Returns 3 images as an array in fixed order:
image1.png
image2.png
image3.png

Reply
type DashboardImagesReply struct {
  OK      bool
  Message string
  Items   []DashboardAsset
}

Method: FileService.GetDashboardPDFs
Returns 2 PDFs as an array in fixed order:
doc1.pdf
doc2.pdf

Reply
type DashboardPDFsReply struct {
  OK      bool
  Message string
  Items   []DashboardAsset
}

## Run
From inside file-vm/:
go mod tidy
go run main.go

## How to Test
    - On File-VM: ss -lntp | grep 2345
    - From Web-VM: nc -vz <FILE_VM_IP> 2345
