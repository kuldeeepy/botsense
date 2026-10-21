package main

import (
	"context"
	"net/http"
)

type contextT = context.Context

type connKey struct{}

func withConn(ctx context.Context, c *fpConn) context.Context { return context.WithValue(ctx, connKey{}, c) }

func connFrom(r *http.Request) *fpConn { c, _ := r.Context().Value(connKey{}).(*fpConn); return c }
