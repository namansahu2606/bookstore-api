package handler

import (
	"time"

	"github.com/gin-gonic/gin"
)

const responseTimeHeader = "X-Response-Time"

type timedWriter struct {
	gin.ResponseWriter
	start time.Time
}

func (w *timedWriter) setHeader() {
	if !w.Written() {
		w.Header().Set(responseTimeHeader, time.Since(w.start).String())
	}
}

func (w *timedWriter) Write(b []byte) (int, error) {
	w.setHeader()
	return w.ResponseWriter.Write(b)
}

func (w *timedWriter) WriteString(s string) (int, error) {
	w.setHeader()
	return w.ResponseWriter.WriteString(s)
}

func (w *timedWriter) WriteHeaderNow() {
	w.setHeader()
	w.ResponseWriter.WriteHeaderNow()
}

func RequestTimer() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Writer = &timedWriter{ResponseWriter: c.Writer, start: start}

		c.Next()

		if !c.Writer.Written() {
			c.Header(responseTimeHeader, time.Since(start).String())
		}
	}
}
