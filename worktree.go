func (w *Worktree) PullContext(ctx context.Context, o *PullOptions) error {
	if o == nil {
		o = &PullOptions{}
	}

	r, err := w.r.Remote(o.RemoteName)
	if err != nil {
		return err
	}

	if err := r.FetchContext(ctx, &FetchOptions{...}); err != nil {
		if err == context.Canceled {
			return err
		}
		return err
	}

	// Only proceed to checkout if fetch was successful
	return w.checkout(o)
}