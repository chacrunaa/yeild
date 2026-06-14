package jobs

// RuntimePermission defines a permission of the runtime layer.
type RuntimePermission string

const (
	RuntimePermissionJobsRead  RuntimePermission = "runtime:jobs:read"
	RuntimePermissionJobsRerun RuntimePermission = "runtime:jobs:rerun"
)
