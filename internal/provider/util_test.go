package provider

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/typesense/typesense-go/v3/typesense"
)

func TestSplitCollectionRelatedId(t *testing.T) {
	tests := []struct {
		input          string
		wantCollection string
		wantResource   string
		wantErr        bool
	}{
		{input: "products.doc1", wantCollection: "products", wantResource: "doc1"},
		{input: "products.doc.with.dots", wantCollection: "products", wantResource: "doc.with.dots"},
		{input: "products", wantErr: true},
		{input: ".doc1", wantErr: true},
		{input: "products.", wantErr: true},
		{input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			collection, res, err := splitCollectionRelatedId(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if collection != tt.wantCollection || res != tt.wantResource {
				t.Fatalf("got (%q, %q), want (%q, %q)", collection, res, tt.wantCollection, tt.wantResource)
			}
		})
	}
}

func TestIsNotFound(t *testing.T) {
	notFound := &typesense.HTTPError{Status: 404, Body: []byte(`{"message": "Not Found"}`)}

	if !isNotFound(notFound) {
		t.Error("404 HTTPError should be not found")
	}
	if !isNotFound(fmt.Errorf("wrapped: %w", notFound)) {
		t.Error("wrapped 404 HTTPError should be not found")
	}
	if isNotFound(&typesense.HTTPError{Status: 500, Body: []byte("Not Found")}) {
		t.Error("500 HTTPError must not be treated as not found, even if the body says so")
	}
	if isNotFound(errors.New("Not Found")) {
		t.Error("plain error must not be treated as not found")
	}
	if isNotFound(nil) {
		t.Error("nil must not be treated as not found")
	}
}

func TestEmptyStringAsNull(t *testing.T) {
	empty := ""
	value := "shoe"

	if !emptyStringAsNull(nil).IsNull() {
		t.Error("nil should map to null")
	}
	if !emptyStringAsNull(&empty).IsNull() {
		t.Error("empty string should map to null")
	}
	if got := emptyStringAsNull(&value).ValueString(); got != value {
		t.Errorf("got %q, want %q", got, value)
	}
}

func TestFilterDocumentKeys(t *testing.T) {
	retrieved := map[string]interface{}{
		"id":        "doc1",
		"title":     "Shoe",
		"price":     float64(10),
		"embedding": []interface{}{0.1, 0.2},
	}

	t.Run("keeps only managed keys", func(t *testing.T) {
		keys := documentKeys(map[string]interface{}{"id": "doc1", "title": "x", "price": 1})
		got := filterDocumentKeys(retrieved, keys)
		want := map[string]interface{}{"title": "Shoe", "price": float64(10)}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("nil keys keeps everything but id", func(t *testing.T) {
		got := filterDocumentKeys(retrieved, nil)
		if _, ok := got["id"]; ok {
			t.Fatal("id must be removed")
		}
		if len(got) != 3 {
			t.Fatalf("got %d keys, want 3", len(got))
		}
	})
}

func TestBuildDocumentPatch(t *testing.T) {
	prior := map[string]interface{}{"title": "Shoe", "subtitle": "Red", "embedding": []interface{}{0.1}}
	desired := map[string]interface{}{"id": "doc1", "title": "Boot", "price": 10}
	skip := map[string]struct{}{"embedding": {}}

	got := buildDocumentPatch(prior, desired, skip)
	want := map[string]interface{}{"title": "Boot", "price": 10, "subtitle": nil}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
