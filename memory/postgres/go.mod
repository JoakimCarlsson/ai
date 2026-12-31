module github.com/joakimcarlsson/ai/memory/postgres

go 1.26.0

require (
	github.com/google/uuid v1.6.0
	github.com/joakimcarlsson/ai/message v0.7.1
	github.com/joakimcarlsson/ai/session v0.1.10
	github.com/lib/pq v1.12.3
)

replace (
	github.com/joakimcarlsson/ai/message => ../../message
	github.com/joakimcarlsson/ai/session => ../../session
)
