package ziggy

import (
	"strings"

	"go.laravel.com/web"
)

// anyMethods are the methods of a route that matches every method, such as
// one registered with Router.Any, in the order PHP Laravel lists them.
var anyMethods = []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}

// A Pair is one entry of an object whose keys keep their order, such as a
// route's wheres or bindings.
type Pair struct {
	Key   string
	Value string
}

// A Route is a route entry in Ziggy's config, in the shape PHP Ziggy emits.
type Route struct {
	// Name is the route's name, such as "posts.show".
	Name string
	// URI is the path without its leading slash, or "/" for the root.
	URI string
	// Methods are the HTTP methods, including HEAD for a GET route.
	Methods []string
	// Wheres are the regular expressions that parameters must match, in URI
	// order.
	Wheres []Pair
	// Domain is the host pattern, such as "{account}.example.com", or "".
	Domain string
	// Parameters are the parameter names: the domain's first, then the
	// path's, in order.
	Parameters []string
	// Bindings are the model fields that bound parameters are found by, such
	// as post's slug in "/blog/{post:slug}", in URI order.
	Bindings []Pair
}

// Translate turns a route from the application's route table into a Ziggy
// route entry.
//
// Wildcards, such as {path...}, become {path} with a where of ".*", which
// tells ziggy-js to keep the value's slashes. The framework doesn't expose the
// patterns of other constraints, so they aren't included.
func Translate(route web.Route) Route {
	translated := Route{
		Name:       route.Name,
		Domain:     route.Domain,
		Methods:    methods(route.Methods),
		Parameters: domainParameters(route.Domain),
	}

	var segments []string
	for segment := range strings.SplitSeq(route.URI, "/") {
		if segment == "" {
			continue
		}
		placeholder, ok := strings.CutPrefix(segment, "{")
		if placeholder, ok = strings.CutSuffix(placeholder, "}"); !ok {
			segments = append(segments, segment)
			continue
		}

		name, optional := strings.CutSuffix(placeholder, "?")
		name, wildcard := strings.CutSuffix(name, "...")
		name, field, bound := strings.Cut(name, ":")

		if wildcard {
			translated.Wheres = append(translated.Wheres, Pair{name, ".*"})
		}
		// Only explicit keys are known, so other model parameters are left to
		// ziggy-js's default of id.
		if bound {
			translated.Bindings = append(translated.Bindings, Pair{name, field})
		}
		translated.Parameters = append(translated.Parameters, name)
		if optional {
			name += "?"
		}
		segments = append(segments, "{"+name+"}")
	}

	translated.URI = "/"
	if len(segments) > 0 {
		translated.URI = strings.Join(segments, "/")
	}

	return translated
}

// methods returns the methods as PHP Ziggy lists them. The route table already
// adds HEAD to GET routes, and lists no methods for a route that matches every
// method.
func methods(methods []string) []string {
	if len(methods) == 0 {
		return anyMethods
	}

	return methods
}

// domainParameters returns the parameter names in a domain pattern, such as
// account in {account}.example.com.
func domainParameters(domain string) []string {
	var parameters []string
	for label := range strings.SplitSeq(domain, ".") {
		if name, ok := strings.CutPrefix(label, "{"); ok {
			if name, ok = strings.CutSuffix(name, "}"); ok {
				parameters = append(parameters, name)
			}
		}
	}

	return parameters
}
