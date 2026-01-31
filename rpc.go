package main

// When Map Worker finishes, it sends this to Master
type MapDone struct {
    WorkerId string
    Files    []string
    Sizes    []int
}

// Reduce Worker sends final result to Master
type ReduceResult struct {
    What  string // "cat" or "dog"
    Total int
}

// Reduce Worker asks Map Worker for a file
type AskForFile struct {
    FileName string
}

// Map Worker gives file to Reduce Worker
type GiveFile struct {
    Data []byte
}

// Empty message
type Empty struct{}