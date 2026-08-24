package quota

import "path/filepath"

// Usage returns the quota state of every registered string.
func (svc *Service) Usage() ([]Quota, error) {
	dir := svc.paths.QuotaDir()
	names, err := svc.store.List(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Quota, 0, len(names))
	for _, name := range names {
		var quota Quota
		if err := svc.store.Read(filepath.Join(dir, name), &quota); err != nil {
			return nil, err
		}
		out = append(out, quota)
	}
	return out, nil
}
