package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"net/rpc"
	"sync"
)

// Master struct - stores information
type Master struct {
    mu           sync.Mutex
    workers      map[string][]string  // task -> list of workers
    catTotal     int
    dogTotal     int
    resultsReady bool
}

// When Map Worker calls this: "Master, I finished!"
func (m *Master) WorkerDone(args MapDone, reply *Empty) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    fmt.Println("Master: Worker", args.WorkerId, "finished")
    fmt.Println("  Files created:", args.Files)
    fmt.Println("  File sizes:", args.Sizes)
    
    if m.workers == nil {
        m.workers = make(map[string][]string)
    }
    m.workers["task1"] = append(m.workers["task1"], args.WorkerId)
    
    // Check if all 3 workers finished
    if len(m.workers["task1"]) == 3 {
        fmt.Println("--- All 3 Map Workers finished! ---")
    }
    
    return nil
}

// When Reduce Worker asks: "Master, where can I find data?"
func (m *Master) GetWorkers(task string, reply *[]string) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    fmt.Println("Master: Reduce worker asking for map workers")
    
    if w, ok := m.workers[task]; ok {
        *reply = w
        fmt.Println("  Telling reduce worker about:", w)
    } else {
        *reply = []string{}
        fmt.Println("  No workers finished yet")
    }
    
    return nil
}

// NEW: Reduce Worker sends final result to Master
func (m *Master) ReduceDone(args ReduceResult, reply *Empty) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    fmt.Println("Master: Reduce worker finished for", args.What)
    fmt.Println("  Total", args.What, "=", args.Total)
    
    // Save the result
    if args.What == "cat" {
        m.catTotal = args.Total
    } else if args.What == "dog" {
        m.dogTotal = args.Total
    }
    
    // Check if both results are in
    if m.catTotal > 0 && m.dogTotal > 0 && !m.resultsReady {
        m.resultsReady = true
        fmt.Println("\n========================================")
        fmt.Println("         🎉 FINAL RESULTS 🎉")
        fmt.Println("========================================")
        fmt.Printf("  Total CATS: %d\n", m.catTotal)
        fmt.Printf("  Total DOGS: %d\n", m.dogTotal)
        fmt.Println("========================================")
        
        // Save to file
        ioutil.WriteFile("FINAL-RESULTS.txt", 
            []byte(fmt.Sprintf("CATS: %d\nDOGS: %d", m.catTotal, m.dogTotal)), 
            0644)
        fmt.Println("Results saved to FINAL-RESULTS.txt")
    }
    
    return nil
}

func main() {
    master := &Master{}
    
    rpc.Register(master)
    
    listener, err := net.Listen("tcp", ":1234")
    if err != nil {
        log.Fatal("Cannot start Master:", err)
    }
    
    fmt.Println("✅ Master started on port 1234")
    fmt.Println("Waiting for workers...")
    
    rpc.Accept(listener)
}