package middleware

import "context"

func withIdentity(ctx context.Context, identity Identity) context.Context {
	return context.WithValue(ctx, userKey, identity)
}
