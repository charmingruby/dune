package endpoint_test

import (
	"os"
	"testing"

	"github.com/charmingruby/erebor/o11y/logging"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	"github.com/charmingruby/dune/services/ticket/internal/ticket/client/notifier"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/http/endpoint"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/repository"
	"github.com/charmingruby/dune/services/ticket/internal/ticket/usecase"
	"github.com/charmingruby/dune/services/ticket/test/container"
)

func TestMain(m *testing.M) {
	logging.InitLogger()
	os.Exit(m.Run())
}

func newTestEndpoint(t *testing.T) (*endpoint.Endpoint, *usecase.Usecase) {
	t.Helper()

	db := container.StartPostgres(t)

	repo, err := repository.NewTicketRepository(db)
	require.NoError(t, err)

	uc := usecase.New(repo, repository.NewTransactionManager(db), notifier.NewMemory())

	return endpoint.New(chi.NewRouter(), uc), uc
}
