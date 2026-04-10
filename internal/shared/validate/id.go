package validate

import "github.com/google/uuid"

func ResourceID(id string) bool {
	if id == "" || id == "undefined" {
		return false
	}
	_, err := uuid.Parse(id)
	return err == nil
}
