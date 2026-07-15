package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"os"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type LoginArgs struct {
	Username string
	Password string
}

type LoginResponse struct {
	Success bool
	Message string
	Role    string
}

type AuthService struct {
	Users []User
}

func hashPassword(password string) string {
	h := sha256.New()
	h.Write([]byte(password))
	return hex.EncodeToString(h.Sum(nil))
}

func (s *AuthService) loadUsers() {
	jsonFile, err := os.Open("users_hashed.json")
	if err != nil {
		log.Fatal("Error opening users_hashed.json: ", err)
	}
	defer jsonFile.Close()

	byteValue, _ := ioutil.ReadAll(jsonFile)
	err = json.Unmarshal(byteValue, &s.Users)
	if err != nil {
		log.Fatal("Error parsing users_hashed.json: ", err)
	}
	fmt.Printf("Loaded %d users from database (SHA-256 Mode).\n", len(s.Users))
}

func (s *AuthService) Login(args *LoginArgs, reply *LoginResponse) error {
	fmt.Printf("Auth Request: User=%s\n", args.Username)

	inputHash := hashPassword(args.Password)

	for _, user := range s.Users {
		if user.Username == args.Username {
			if user.Password == inputHash {
				reply.Success = true
				reply.Message = "Authentication Successful"
				reply.Role = user.Role
				return nil
			}
			break
		}
	}

	reply.Success = false
	reply.Message = "Invalid Username or Password"
	return nil
}

func main() {
	auth := new(AuthService)
	auth.loadUsers()

	err := rpc.Register(auth)
	if err != nil {
		log.Fatal("RPC Register Error: ", err)
	}

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		log.Fatal("Listen Error: ", err)
	}

	fmt.Println("Auth Service (SHA-256 Secure Version) is running on port 1234...")
	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go func(c net.Conn) {
			defer c.Close()
			rpc.ServeCodec(jsonrpc.NewServerCodec(c))
		}(conn)
	}
}
