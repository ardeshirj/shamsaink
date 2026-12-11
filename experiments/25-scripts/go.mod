module scripts

go 1.27

require (
	golang.org/x/image v0.47.0
	shamsainkengine v0.0.0
)

require golang.org/x/text v0.43.0 // indirect

replace shamsainkengine => ../../engine/go
