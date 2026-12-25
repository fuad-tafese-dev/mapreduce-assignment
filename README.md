# Simple MapReduce Implementation

This was an assignment for my Distributed Systems course (CSEG6108) at ASTU. The task was to understand how MapReduce works by building a very simple version of it myself, in Go.

The program counts how many times the words "cat" and "dog" appear in some text files, but the counting is split between different workers, like in a real distributed system. There is one master (`master.go`) that coordinates everything, map workers (`mapworker.go`) that read the input files in `test_files/` and count the words, and a reduce worker (`reduceworker.go`) that adds up the results from all the map workers. They talk to each other over TCP sockets, and I used Go's gob encoding to send the data.

Honestly, the hardest part for me was getting the workers to register with the master and send their results back in the right order. The final output is written to `output/result.txt`. For the sample input the result is cat: 15 and dog: 12.

## How to run it

You need Go installed. Open separate terminals for each part, and start the master first:

```
go run master.go
```

Then start three map workers, each in its own terminal:

```
go run mapworker.go
```

Then the reduce worker:

```
go run reduceworker.go
```

When everything is connected, the master assigns the files, the map workers count the words, the reduce worker adds everything together, and you can check the answer in `output/result.txt`.

This is only a learning project, so it is not built for big data or for handling workers that crash. But it helped me understand the basic idea behind MapReduce much better than just reading about it.

Fuad Tafese — github.com/fuad-tafese-dev
