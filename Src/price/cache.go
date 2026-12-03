package main

import (
	"time"
)

type cached struct {
	at      time.Time
	lines   []Line
	groups  []group
	filters []Filter
	item    *Item
	opts    []Line
}

var resultCache = map[string]cached{}

var cacheBust time.Time

const cacheFor = 10 * time.Minute
