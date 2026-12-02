//go:build integration

package persist_test

import (
	"testing"

	"gorm.io/gorm"

	"github.com/parmalt/backend/db/testdb"
)

// testDB é a conexão com o container de PostgreSQL compartilhado por todos os
// testes deste pacote.
var testDB *gorm.DB

// TestMain sobe os containers que o pacote precisa, para os testes rodarem
// em paralelo dentro deles.
func TestMain(m *testing.M) {
	testdb.Run(m, testdb.Postgres(&testDB))
}
