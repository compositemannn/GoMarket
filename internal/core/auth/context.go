package core_auth_jwt

import "context"

func WithUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, "userID", userID)
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value("userID").(int64)
	return userID, ok
}
