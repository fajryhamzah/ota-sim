package logger

import (
	"context"
	"encoding/json"
	"log"

	"github.com/fajryhamzah/ota-sim/middlewares"
)

func Log(ctx context.Context, err error, req any) {
	traceId, _ := middlewares.GetTraceId(ctx)

	var jsonData string
	if req != nil {
		b, err := json.Marshal(req)
		if err != nil {
			jsonData = `"failed to marshall req for logging"`
		} else {
			jsonData = string(b)
		}
	}

	log.Printf("trace_id=%s msg=%s req=%s", traceId, err.Error(), jsonData)
}
