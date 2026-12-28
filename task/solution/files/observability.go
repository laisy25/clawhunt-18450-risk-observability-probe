// Copyright (c) 2023
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
//
// Bid-stage observability probe implementation.
package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/skyhackvip/risk_engine/internal/dto"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
)

type cachedRun struct {
	code   int
	result *dto.EngineRunResponse
	errs   string
}

type obsState struct {
	mu     sync.Mutex
	seen   map[string]cachedRun
	counts map[string]uint64
}

var probeObs = &obsState{
	seen:   make(map[string]cachedRun),
	counts: make(map[string]uint64),
}

var probeActionPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)

func probeAction(result *dto.EngineRunResponse) string {
	if result == nil {
		return "none"
	}
	for i := len(result.NodeResults) - 1; i >= 0; i-- {
		value, ok := result.NodeResults[i]["Value"].(string)
		if ok && value != "" {
			if probeActionPattern.MatchString(value) {
				return value
			}
			return "none"
		}
	}
	return "none"
}

func probeEscape(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	return value
}

func (state *obsState) countLocked(flow string, result *dto.EngineRunResponse) {
	if result == nil {
		return
	}
	key := fmt.Sprintf("flow=\"%s\",action=\"%s\"", probeEscape(flow), probeEscape(probeAction(result)))
	state.counts[key]++
}

func probeMetrics(c *gin.Context) {
	probeObs.mu.Lock()
	keys := make([]string, 0, len(probeObs.counts))
	for key := range probeObs.counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	body := &strings.Builder{}
	body.WriteString("# HELP risk_engine_requests_total Successful engine runs counted once per unique req_id.\n")
	body.WriteString("# TYPE risk_engine_requests_total counter\n")
	for _, key := range keys {
		fmt.Fprintf(body, "risk_engine_requests_total{%s} %d\n", key, probeObs.counts[key])
	}
	probeObs.mu.Unlock()
	c.Data(http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", []byte(body.String()))
}
