package agent

import (
	"log"
	"sync"

	"github.com/ghostcli/ghostcli/internal/discovery"
	"github.com/ghostcli/ghostcli/internal/proxy"
)

// DiscoveryInterceptor envuelve otro interceptor y captura tráfico para descubrir GraphQL y REST automáticamente.
type DiscoveryInterceptor struct {
	inner   proxy.Interceptor
	mu      sync.RWMutex
	graphql map[string]*discovery.GraphQLSchema
	rest    []discovery.RESTEndpoint
}

func NewDiscoveryInterceptor(inner proxy.Interceptor) *DiscoveryInterceptor {
	return &DiscoveryInterceptor{
		inner:   inner,
		graphql: make(map[string]*discovery.GraphQLSchema),
	}
}

func (d *DiscoveryInterceptor) OnRequest(req *proxy.Request) (*proxy.Request, error) {
	// Auto-descubrimiento (asíncrono para no ralentizar)
	go d.analyzeRequest(req)

	return d.inner.OnRequest(req)
}

func (d *DiscoveryInterceptor) OnResponse(resp *proxy.Response) (*proxy.Response, error) {
	return d.inner.OnResponse(resp)
}

func (d *DiscoveryInterceptor) analyzeRequest(req *proxy.Request) {
	// GraphQL
	if discovery.IsGraphQLEndpoint(req.URL) {
		d.mu.RLock()
		_, exists := d.graphql[req.URL]
		d.mu.RUnlock()
		if !exists {
			schema, err := discovery.DiscoverGraphQL(req.URL, req.Headers)
			if err == nil {
				d.mu.Lock()
				d.graphql[req.URL] = schema
				d.mu.Unlock()
				log.Printf("[Discovery] GraphQL schema found at %s", req.URL)
				PublishEvent("discovery.graphql", schema)
			} else {
				log.Printf("[Discovery] GraphQL discovery failed for %s: %v", req.URL, err)
			}
		}
	}

	// REST (siempre añade endpoint único)
	ep := discovery.DiscoverREST(req)
	d.mu.Lock()
	// evitar duplicados simple
	found := false
	for _, e := range d.rest {
		if e.Method == ep.Method && e.Path == ep.Path {
			found = true
			break
		}
	}
	if !found {
		d.rest = append(d.rest, ep)
		PublishEvent("discovery.rest", ep)
	}
	d.mu.Unlock()
}

// GetGraphQLSchemas devuelve todos los esquemas GraphQL descubiertos.
func (d *DiscoveryInterceptor) GetGraphQLSchemas() []*discovery.GraphQLSchema {
	d.mu.RLock()
	defer d.mu.RUnlock()
	var out []*discovery.GraphQLSchema
	for _, v := range d.graphql {
		out = append(out, v)
	}
	return out
}

// GetRESTEndpoints devuelve todos los endpoints REST descubiertos (únicos).
func (d *DiscoveryInterceptor) GetRESTEndpoints() []discovery.RESTEndpoint {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return discovery.MergeEndpoints(d.rest)
}
