package graphql

import "testing"

func TestMinifyQuery(t *testing.T) {
	in := `
		# fetch user
		query GetUser($id: ID!) {
			user(id: $id) {
				id
				name # display name
				bio(note: "hello   world")
			}
		}
	`
	want := `query GetUser($id:ID!){user(id:$id){id name bio(note:"hello   world")}}`
	if got := MinifyQuery(in); got != want {
		t.Errorf("MinifyQuery() =\n%s\nwant:\n%s", got, want)
	}
}
