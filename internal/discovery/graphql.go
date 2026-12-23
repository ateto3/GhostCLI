package discovery

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ghostcli/ghostcli/internal/proxy"
)

// GraphQLSchema almacena la información de un esuema GraphQL descubierto
type GraphQLSchema struct {
	Endpoint  string         `json:"endpoint"`
	Types     []GraphQLType  `json:"types"`
	Queries   []GraphQLField `json:"queries"`
	Mutations []GraphQLField `json:"mutations"`
}

// GraphQLType representa un tipo GraphQL
type GraphQLType struct {
	Name   string         `json:"name"`
	Kind   string         `json:"kind"`
	Fields []GraphQLField `json:"fields,omitempty"`
}

// GraphQLField representa un campo de un tipo GraphQL
type GraphQLField struct {
	Name string       `json:"name"`
	Type TypeRef      `json:"type"`
	Args []GraphQLArg `json:"args,omitempty"`
}

// GraphQLArg representa un argumeto de un campo
type GraphQLArg struct {
	Name string  `json:"name"`
	Type TypeRef `json:"type"`
}

type TypeRef struct {
	Name string `json:"name"`
	Kind string `json:"kind,omitempty"`
}

// DiscoverGraphQL intenta obtener el esquema GraphQL de un endpoint.
// Envía una consulta de introspección estándar
func DiscoverGraphQL(endpoint string, headers map[string]string) (*GraphQLSchema, error) {
	introspectionQuery := `{"query": "{__schema { types { name kind fields { name type { name kind } args { name type {name kind }}}} queryType { fields { name type { name } args { name type { name }}}} mutationType { fields { name type { name } args {name type {name}}}}}}"}`
	req := &proxy.Request{
		Method:  "POST",
		URL:     endpoint,
		Headers: headers,
		Body:    []byte(introspectionQuery),
	}
	if req.Headers == nil {
		req.Headers = make(map[string]string)
	}
	req.Headers["Content-Type"] = "application/json"

	resp, err := proxy.SendRequest(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Introspección devolvió %d", resp.StatusCode)
	}
	var result struct {
		Data struct {
			Schema struct {
				Types     []GraphQLType `json:"types"`
				QueryType *struct {
					Fields []GraphQLField `json:"fields"`
				} `json:"queryType"`
				MutationType *struct {
					Fields []GraphQLField `json:"fields"`
				} `json:"mutationType"`
			} `json:"__schema"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		return nil, err
	}
	schema := &GraphQLSchema{
		Endpoint: endpoint,
		Types:    result.Data.Schema.Types,
	}
	if result.Data.Schema.QueryType != nil {
		schema.Queries = result.Data.Schema.QueryType.Fields
	}
	if result.Data.Schema.MutationType != nil {
		schema.Mutations = result.Data.Schema.MutationType.Fields
	}
	return schema, nil
}

// IsGraphQLEndpoint comprueba si una URL parece un endpoint GraphQL
func IsGraphQLEndpoint(url string) bool {
	return strings.Contains(strings.ToLower(url), "graphql")
}
