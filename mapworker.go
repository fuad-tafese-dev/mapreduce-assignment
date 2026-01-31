package main

import (
	"fmt"
	"io/ioutil"
	"net"
	"net/rpc"
	"os"
	"strings"
	"time"
)

// MapWorker can serve files to Reduce Workers
type MapWorkerServer struct {
    WorkerId string
}

// Reduce Worker calls this: "Give me file XYZ"
func (m *MapWorkerServer) GetFile(args AskForFile, reply *GiveFile) error {
    fmt.Println("Map Worker", m.WorkerId, ": Reduce worker asked for", args.FileName)
    
    // Read the file we created earlier
    data, err := ioutil.ReadFile(args.FileName)
    if err != nil {
        reply.Data = []byte("0") // If error, send "0"
    } else {
        reply.Data = data
    }
    
    return nil
}

func main() {
    if len(os.Args) < 4 {
        fmt.Println("Usage: go run mapworker.go <worker-id> <port> <input-file>")
        fmt.Println("Example: go run mapworker.go worker1 5001 test_files/file1.txt")
        return
    }
    
    workerId := os.Args[1]      // "worker1"
    port := os.Args[2]          // "5001"
    inputFile := os.Args[3]     // "test_files/file1.txt"
    
    fmt.Println("🗺️  Starting Map Worker", workerId, "on port", port)
    
    // Start server for Reduce Workers to connect to
    server := &MapWorkerServer{WorkerId: workerId}
    rpc.Register(server)
    
    listener, err := net.Listen("tcp", ":"+port)
    if err != nil {
        fmt.Println("Error starting worker:", err)
        return
    }
    
    // Start accepting connections in background
    go func() {
        for {
            conn, _ := listener.Accept()
            go rpc.ServeConn(conn)
        }
    }()
    
    // Wait a bit for server to start
    time.Sleep(1 * time.Second)
    
    // Now read the input file and count
    fmt.Println("Reading file:", inputFile)
    
    data, err := ioutil.ReadFile(inputFile)
    if err != nil {
        fmt.Println("Cannot read file:", err)
        return
    }
    
    text := string(data)
    words := strings.Fields(text)
    
    // Count cats and dogs
    cats := 0
    dogs := 0
    
    for _, word := range words {
        if word == "cat" {
            cats++
        }
        if word == "dog" {
            dogs++
        }
    }
    
    fmt.Println("Found:", cats, "cats,", dogs, "dogs")
    
    // Create output files (like saving chopped vegetables)
    catFile := fmt.Sprintf("cats-%s.txt", workerId)  // Example: cats-worker1.txt
    dogFile := fmt.Sprintf("dogs-%s.txt", workerId)  // Example: dogs-worker1.txt
    
    // Write counts to files
    ioutil.WriteFile(catFile, []byte(fmt.Sprintf("%d", cats)), 0644)
    ioutil.WriteFile(dogFile, []byte(fmt.Sprintf("%d", dogs)), 0644)
    
    fmt.Println("Created files:", catFile, "and", dogFile)
    
    // Now tell Master we're done!
    fmt.Println("Calling Master to say I'm finished...")
    
    client, err := rpc.Dial("tcp", "localhost:1234")
    if err != nil {
        fmt.Println("Cannot connect to Master:", err)
        return
    }
    defer client.Close()
    
    // Prepare message for Master
    doneMsg := MapDone{
        WorkerId: workerId,
        Files:    []string{catFile, dogFile},
        Sizes:    []int{cats, dogs}, // Using counts as sizes for simplicity
    }
    
    var reply Empty
    err = client.Call("Master.WorkerDone", doneMsg, &reply)
    if err != nil {
        fmt.Println("Error calling Master:", err)
        return
    }
    
    fmt.Println("✅ Map Worker", workerId, "finished and notified Master")
    fmt.Println("Waiting for Reduce Workers to ask for data...")
    
    // Keep running to serve files to Reduce Workers
    select {} // This keeps program running forever
}