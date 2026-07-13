# aisimovbench
Benchmark tool for testing the speed of integer calculations on multiprocessor systems.



Usage of aisimov-bench -format text or string
    	Output format: text or json (default "text")

example 1 with text output:

	'$ aisimov-bench -format text

	Detected 8 CPU cores. Starting integer benchmark for 10 seconds...

	=== CPU Integer Benchmark Results ===
	Timestamp:          2026-07-13T08:22:02Z
	Duration:           10.015 seconds
	Cores used:         8
	Total operations:   4349756250000
	Ops/second:         434313901950.26
	Ops/core/second:    54289237743.78'

example 3 with json output:

	'$ aisimov-bench -format json
	
	Detected 8 CPU cores. Starting integer benchmark for 10 seconds...
	{
	  "timestamp": "2026-07-13T08:22:22Z",
	  "duration_seconds": 10.011401979,
	  "total_operations": 4313815000000,
	  "ops_per_second": 430890199898.94464,
	  "ops_per_core": 53861274987.36808,
	  "cores_used": 8
	}'

