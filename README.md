# IP Processor with Aerospike

This Go program processes a file containing IP addresses, updates a central counter for each IP in Aerospike, and generates a summary file with statistics from the current run.

## Features

- Reads a file with IP addresses (one per line).  
- Increments each IP count in Aerospike (shared datastore).  
- Supports **Synchronous** and **Asynchronous** processing modes.  
- Generates a **summary file** with:  
  - Count of each IP for the current run.  
  - Total processing time.  
- Supports custom Aerospike host and port (default: `localhost:3000`). 

### 1. Prerequisites
- **Go:** 1.25.3
- **Docker & Docker Compose:** Required for the `rundb` command.

## Getting started

``` make rundb ```
this will start aerospike in container.


``` make sync ```
this will run application in sync mode + picks up `random_ips_with_duplicates.txt` for further processing.

``` make async ```
this will run application in async mode + picks up `random_ips_with_duplicates.txt` for further processing.

Alternatively you can build and run application using `make run` (in default sync mode).

## Bonus part

To run application on custom port you need 3 things:

- Change `aerospike.conf` network > serivce > port to 3005. 
- Change `docker-compose.yaml` services > aerospike > ports to 3005:3005.
- Pass the new port when running application `go run . --port=3005 --mode=sync`
