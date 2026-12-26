package main

// The Halloween special. It has no score to bend: both languages play the same
// scenes at the same seconds. A line with a time below zero starts that long
// after the line before it.

const specialRun = 87.5

var specialLines = []line{
	{2.0, "warning", 0, 0, 0},
	{11.3, "mill", 0, 0, -0.3}, {-1.0, "mill", 1, 0, 0.1},
	{21.9, "company", 0, 0, -0.1}, {-0.4, "company", 1, 0, 0.1},
	{28.8, "company", 2, 0, -0.1}, {-0.4, "company", 3, 0, 0.1},
	{35.7, "company", 4, 0, -0.1}, {-0.5, "company", 5, 0, 0.1},
	{43.8, "march", 0, 0, 0}, {-0.8, "march", 1, 0, 0.2},
	{54.4, "window", 0, 0, 0.1}, {-1.3, "window", 1, 0, -0.1},
	{66.6, "morning", 0, -0.5, 0}, {-1.5, "morning", 1, -2, 0.3}, {-1.0, "morning", 2, -2, -0.2},
}

// The old themes at four fifths of their speed, so lower too.
const slow = "aresample=48000,asetrate=38400"

var specialMusic = []sound{
	{at: 0.2, stop: 9.0, file: "m_title", dB: -5, in: 0.6, out: 0.15, filter: slow},
	{at: 21.0, stop: 43.0, file: "m_night", dB: -8, in: 0.8, out: 1.0, filter: slow},
	{at: 43.0, stop: 51.0, file: "m_parade", dB: -4, out: 0.8, filter: slow},
	// The party stops dead.
	{at: 51.0, stop: 54.25, file: "m_feast", dB: -6, in: 0.3, out: 0.04},
	{at: 65.6, stop: 78.0, file: "m_rest", dB: -7, in: 0.8, out: 1.5},
	{at: 78.0, stop: 85.0, file: "m_credits", dB: -4, in: 0.2, out: 0.8, filter: slow},
}

var specialEffects = []sound{
	{at: 9.0, stop: 21.2, file: "mill", dB: -7, in: 0.3, out: 0.6, loop: true, pan: -0.4, filter: slow},
	{at: 51.0, stop: 54.25, file: "laugh", dB: -14, in: 0.3, out: 0.04, pan: 0.2},
	{at: 51.0, stop: 57.9, file: "night", dB: -5, in: 0.5, out: 0.1, loop: true},
	// Lights out.
	{at: 58.0, stop: 62.4, file: "woodhooves", dB: 5, out: 0.3, from: 0.4, pan: -0.2},
	{at: 59.9, stop: 62.7, file: "boots", dB: -5, out: 0.2, pan: 0.2},
	{at: 60.9, stop: 63.1, file: "handle", dB: -3, out: 0.1, pan: 0.4},
	{at: 63.4, stop: 64.95, file: "bray", dB: -7, out: 0.02, pan: -0.2}, {at: 63.4, stop: 64.95, file: "howl", dB: -8, out: 0.02, pan: 0.2},
	{at: 63.4, stop: 64.95, file: "yowl", dB: -8, out: 0.02, pan: -0.1}, {at: 63.4, stop: 64.95, file: "crow", dB: -9, out: 0.02, pan: 0.1},
	{at: 65.4, stop: 78.0, file: "../dog/raw/birds", dB: 1, in: 0.6, out: 0.6, loop: true},
	{at: 65.4, stop: 78.0, file: "fire", dB: -14, in: 0.6, out: 0.6, loop: true, pan: 0.3},
	{at: 85.5, stop: 87.4, file: "handle", dB: -4, out: 0.2, pan: 0.2},
}
