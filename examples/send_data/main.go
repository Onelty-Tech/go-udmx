package main

import (
	"fmt"
	"main/udmx"

	"github.com/google/gousb"
)

func main() {
	// Create the context to keep it as a service
	ctx := gousb.NewContext()
	defer ctx.Close()
	fmt.Println("Looking for a uDMX adapter...")
	/*
		This opens the uDMX device, returning the structure.
	*/
	device, err := udmx.NewUDMXDevice(nil, nil, ctx)
	if err != nil {
		panic(err)
	}
	/*
		For example, we can send data to channel 8 with a value of 125
	*/
	if err := device.Set(8, 125); err != nil {
		panic(err)
	}
	fmt.Println("...")
	fmt.Println("Adapter found. Sending data...")
}
