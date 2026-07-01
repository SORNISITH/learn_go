module main

go 1.26.2

replace app/greeting => ./greetings

replace app/recursion => ./recursion

require (
	app/greeting v0.0.0-00010101000000-000000000000
	app/recursion v0.0.0-00010101000000-000000000000
	rsc.io/quote v1.5.2
)

require (
	golang.org/x/text v0.0.0-20170915032832-14c0d48ead0c // indirect
	rsc.io/sampler v1.3.0 // indirect
)
