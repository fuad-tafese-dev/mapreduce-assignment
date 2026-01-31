# Simple MapReduce Implementation

## 📚 Assignment: Distributed Systems - MapReduce Basic Communication Flow

### 👨‍🎓 Student Info
- **Name**: Fuad Tafese
- **Student ID**: 
- **Course**: Distributed Systems(CSEG6108)
- **Date**: 1/31/2026

---

## 🎯 Project Overview
This is a simple MapReduce implementation that demonstrates the basic communication flow between Master, Map Workers, and Reduce Workers as required by the assignment.

**What it does**: Counts the number of "cat" and "dog" words in text files using distributed processing.

---
## 📂 Files in This Project

| File | Purpose |
|------|---------|
| `master.go` | Master server that coordinates workers |
| `mapworker.go` | Map worker that reads files and counts words |
| `reduceworker.go` | Reduce worker that adds up totals |
| `rpc.go` | Shared message types for RPC communication |
| `test_files/` | Sample input files for testing |
| `go.mod` | Go module file |

---

## 🚀 How to Run

### Step 1: Start Master Server
Open Terminal 1:
```bash
go run master.go rpc.go
Step 2: Start 3 Map Workers
Open Terminal 2:

bash
go run mapworker.go rpc.go worker1 5001 test_files/file1.txt
Open Terminal 3:

bash
go run mapworker.go rpc.go worker2 5002 test_files/file2.txt
Open Terminal 4:

bash
go run mapworker.go rpc.go worker3 5003 test_files/file3.txt
Step 3: Run Reduce Workers
Open Terminal 5:

bash
# First count cats
go run reduceworker.go rpc.go cat

# Then count dogs
go run reduceworker.go rpc.go dog
✅ Requirements Fulfilled
Requirement	Status	Notes
Map Worker → Master RPC	✅ Done	Map workers call Master.WorkerDone
Send file locations & sizes	✅ Done	Sent in MapDone struct
Master tracks locations	✅ Done	Master stores in workers map
Master → Reduce Worker notification	✅ Done	Reduce calls Master.GetWorkers
Reduce Worker → Map Worker data pull	✅ Done	Reduce calls MapWorkerServer.GetFile
Basic communication flow	✅ Done	All 4 steps implemented
📊 Expected Output
Master Output:
text
✅ Master started on port 1234
Master: Worker worker1 finished
  Files created: [cats-worker1.txt dogs-worker1.txt]
  File sizes: [2 3]
Master: Worker worker2 finished
  Files created: [cats-worker2.txt dogs-worker2.txt]
  File sizes: [1 3]
Master: Worker worker3 finished
  Files created: [cats-worker3.txt dogs-worker3.txt]
  File sizes: [3 2]
--- All 3 Map Workers finished! ---
Master: Reduce worker finished for cat
  Total cat = 6
Master: Reduce worker finished for dog
  Total dog = 8

🎉 FINAL RESULTS 🎉
Total CATS: 6
Total DOGS: 8
Reduce Worker Output (for cats):
text
🔧 Starting Reduce Worker for cat
Master says these workers have data: [worker1 worker2 worker3]
Got from worker1: 2 cat
Got from worker2: 1 cat
Got from worker3: 3 cat
✅ Reduce Worker for cat finished. Total = 6
🧪 Test Files Content
file1.txt: cat dog cat dog dog (2 cats, 3 dogs)
file2.txt: dog dog cat dog (1 cat, 3 dogs)
file3.txt: cat cat cat dog dog (3 cats, 2 dogs)

Final Totals: 6 cats, 8 dogs

📚 What I Learned
How Master-Worker architecture works

RPC communication between processes

MapReduce data flow (Map → Shuffle → Reduce)

Basic distributed coordination

Go programming with goroutines and RPC

🙏 Acknowledgments
Assignment instructions by Dr. Frezewd Lemma

Google MapReduce paper for concept

Go documentation for RPC implementation