package main

import (
	"log"
	"net/http"
	"testing"
	"time"

	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
)

func TestSketchyCNNServer(t *testing.T) {
	m,err:=accounts.GenerateMnemonic(128);
	if err!=nil{
		t.Fatal(err)
	}
	
	srv, err := NewSessionServer(payToAddress, "", "", 1_000_000, 5*time.Minute,m,0)
	if err != nil {
		t.Fatalf("NewSessionServer: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/sketchycnn", srv.HandleSketchyCNN)

	log.Println("test server listening on :4021 (/sketchycnn)")
	if err := http.ListenAndServe(":4021", mux); err != nil {
		t.Fatalf("ListenAndServe: %v", err)
	}
}
