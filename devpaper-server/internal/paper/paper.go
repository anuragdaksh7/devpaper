package paper

import "context"

type Service interface {
	SavePapers(c context.Context, query string) error
}
