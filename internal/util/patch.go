package util

import (
	"encoding/json"

	jsonpatch "github.com/evanphx/json-patch"
)

// MergePatch returns the JSON merge patch from original to modified. An update
// sent as this patch only carries the fields the provider changed, and keeps
// the fields its Go types do not know, such as those of a newer CRD version.
func MergePatch(original, modified interface{}) ([]byte, error) {
	originalJSON, err := json.Marshal(original)
	if err != nil {
		return nil, err
	}
	modifiedJSON, err := json.Marshal(modified)
	if err != nil {
		return nil, err
	}
	return jsonpatch.CreateMergePatch(originalJSON, modifiedJSON)
}
