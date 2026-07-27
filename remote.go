func (r *Remote) FetchContext(ctx context.Context, o *FetchOptions) error {
	// ... existing fetch logic ...
	// Ensure that any created locks are deferred to be cleaned up on error/cancellation
	defer func() {
		if ctx.Err() != nil {
			r.cleanupTemporaryFiles()
		}
	}()

	// Ensure context is checked during network operations
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		// continue fetch
	}
	return nil
}