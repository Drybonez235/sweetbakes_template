#!/bin/bash

while true; do
	go run .
	cp dist/*.html /Users/jonathanlewis/Documents/Projects/sweetbakes

	echo "running move script"
	sleep 5
done
