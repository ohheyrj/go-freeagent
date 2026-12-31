package attachments

import "github.com/ohheyrj/go-freeagent/internal/validate"

// Attachment describes a file and its temporary download URLs. FileSize is
// measured in bytes. ExpiresAt indicates when the ContentSrc URLs expire.
type Attachment struct {
	URL              string `json:"url"`
	ContentSrc       string `json:"content_src"`
	ContentSrcMedium string `json:"content_src_medium"`
	ContentSrcSmall  string `json:"content_src_small"`
	ExpiresAt        string `json:"expires_at"`
	ContentType      string `json:"content_type"`
	FileName         string `json:"file_name"`
	FileSize         int    `json:"file_size"`
	Description      string `json:"description"`
}

// ID extracts the numeric ID from the attachment's URL without an HTTP request.
func (a Attachment) ID() (string, error) {
	return validate.IDFromURL("attachment", a.URL)
}
