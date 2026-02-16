// Package geonerd provides the GeoNerd real-time quiz engine.
//
// The package is intentionally mode-agnostic. It defines a Redis-backed
// game engine, pluggable modes, scoring, practice mode, and live leaderboards.
// All game state is stored in Redis so any backend instance can recover state
// and continue a match after process restarts.
package geonerd
