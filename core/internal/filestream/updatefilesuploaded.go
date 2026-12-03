package filestream

// UploadAcknowledgment identifies the version of a file reported in an accepted POST.
type UploadAcknowledgment struct {
	RelativePath string
	Version      uint64
}

// UploadAcknowledger receives acknowledgments of the original filestream POST.
// Implementations must enqueue work and return without waiting for it.
type UploadAcknowledger interface {
	AcknowledgeUploads([]UploadAcknowledgment)
}

// FilesUploadedUpdate signals that a run file's contents were uploaded.
//
// This is used in some deployments where the backend is not notified when
// files finish uploading.
type FilesUploadedUpdate struct {
	// The path to the file, relative to the run's files directory.
	RelativePath string

	// UploadVersion requests an acknowledgment for this upload if non-nil.
	UploadVersion *uint64 `json:"-"`
}

func (u *FilesUploadedUpdate) Apply(ctx UpdateContext) error {
	req := &FileStreamRequest{
		UploadedFiles: map[string]struct{}{
			u.RelativePath: {},
		},
	}
	if u.UploadVersion != nil {
		req.uploadAcks = []UploadAcknowledgment{{u.RelativePath, *u.UploadVersion}}
	}

	ctx.MakeRequest(req)

	return nil
}
