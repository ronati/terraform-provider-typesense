package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/typesense/typesense-go/v3/typesense"
)

// convert []types.String to []string
func convertTerraformArrayToStringArray(array []types.String) []string {
	arrayString := make([]string, len(array))
	for i, item := range array {
		arrayString[i] = item.ValueString()
	}
	return arrayString
}

// convert []string to []types.String
func convertStringArrayToTerraformArray(array []string) []types.String {
	arrayString := make([]types.String, len(array))
	for i, item := range array {
		arrayString[i] = types.StringValue(item)
	}
	return arrayString
}

// parse string json to map[string]interface{}
func parseJsonStringToMap(jsonString string) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := json.Unmarshal([]byte(jsonString), &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// convert map[string]interface{} to string json
func parseMapToJsonString(data map[string]interface{}) (jsontypes.Normalized, error) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return jsontypes.NewNormalizedNull(), err
	}
	return jsontypes.NewNormalizedValue(string(jsonBytes)), nil
}

// splitCollectionRelatedId splits an import ID of the form <collection>.<resource>
// on the first dot, so resource IDs may themselves contain dots.
func splitCollectionRelatedId(input string) (string, string, error) {
	parts := strings.SplitN(input, ".", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid format, format should be <collection>.<resource>")
	}

	return parts[0], parts[1], nil
}

// isNotFound reports whether err is a Typesense HTTP 404 response.
func isNotFound(err error) bool {
	return isHTTPStatus(err, http.StatusNotFound)
}

// isHTTPStatus reports whether err is a Typesense HTTP response with the given status.
func isHTTPStatus(err error, status int) bool {
	var httpErr *typesense.HTTPError
	return errors.As(err, &httpErr) && httpErr.Status == status
}

// emptyStringAsNull maps a nil or empty API string to a null Terraform value.
func emptyStringAsNull(s *string) types.String {
	if s == nil || *s == "" {
		return types.StringNull()
	}
	return types.StringValue(*s)
}

func createId(collection string, resource string) string {
	return fmt.Sprintf("%s.%s", collection, resource)
}
