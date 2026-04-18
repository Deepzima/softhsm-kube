package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("softhsm-kube server - TODO: implement gRPC server")
	fmt.Printf("SoftHSM2 module path: %s\n", getModulePath())
	fmt.Printf("Listen address: %s\n", getListenAddr())
	os.Exit(0)
}

func getModulePath() string {
	if v := os.Getenv("SOFTHSM2_MODULE"); v != "" {
		return v
	}
	return "/usr/lib/softhsm/libsofthsm2.so"
}

func getListenAddr() string {
	if v := os.Getenv("LISTEN_ADDR"); v != "" {
		return v
	}
	return ":5696"
}
