package main

import (
	"fmt"
	"io/ioutil"
	"net/rpc"
	"os"
	"strconv"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: go run reduceworker.go <cat|dog>")
        return
    }
    
    what := os.Args[1]
    
    if what != "cat" && what != "dog" {
        fmt.Println("Error: must be 'cat' or 'dog'")
        return
    }
    
    fmt.Println("🔧 Starting Reduce Worker for", what)
    
    // Step 1: Ask Master where to find data
    master, err := rpc.Dial("tcp", "localhost:1234")
    if err != nil {
        fmt.Println("Cannot connect to Master:", err)
        return
    }
    defer master.Close()
    
    var workers []string
    master.Call("Master.GetWorkers", "task1", &workers)
    
    fmt.Println("Master says these workers have data:", workers)
    
    if len(workers) == 0 {
        fmt.Println("No workers finished yet!")
        return
    }
    
    // Step 2: Get data from each Map Worker
    total := 0
    
    for _, workerId := range workers {
        port := ""
        if workerId == "worker1" {
            port = "5001"
        } else if workerId == "worker2" {
            port = "5002"
        } else if workerId == "worker3" {
            port = "5003"
        } else {
            continue
        }
        
        // Connect to Map Worker
        mapClient, err := rpc.Dial("tcp", "localhost:"+port)
        if err != nil {
            fmt.Println("Cannot connect to", workerId)
            continue
        }
        
        // Ask for file
        var fileData GiveFile
        filename := ""
        if what == "cat" {
            filename = fmt.Sprintf("cats-%s.txt", workerId)
        } else {
            filename = fmt.Sprintf("dogs-%s.txt", workerId)
        }
        
        ask := AskForFile{FileName: filename}
        mapClient.Call("MapWorkerServer.GetFile", ask, &fileData)
        mapClient.Close()
        
        // Convert to number
        countStr := string(fileData.Data)
        count, _ := strconv.Atoi(countStr)
        
        fmt.Println("Got from", workerId, ":", count, what)
        total += count
    }
    
    // Step 3: Save local result
    outputFile := fmt.Sprintf("total-%s.txt", what)
    ioutil.WriteFile(outputFile, []byte(fmt.Sprintf("%d", total)), 0644)
    fmt.Println("Saved to", outputFile)
    
    // Step 4: NEW - Send result to Master
    result := ReduceResult{
        What:  what,
        Total: total,
    }
    
    var reply Empty
    master.Call("Master.ReduceDone", result, &reply)
    
    fmt.Printf("✅ Reduce Worker for %s finished. Total = %d\n", what, total)
}