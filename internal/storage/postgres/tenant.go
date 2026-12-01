package postgres

import "context"

const LegacyCoworkingID = "00000000-0000-4000-8000-000000000001"

type coworkingKey struct{}

func WithCoworking(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, coworkingKey{}, id)
}

func coworkingID(ctx context.Context) string {
	if id, ok := ctx.Value(coworkingKey{}).(string); ok && id != "" {
		return id
	}
	return LegacyCoworkingID
}
