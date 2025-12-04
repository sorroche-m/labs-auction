package auction_test

import (
	"context"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/infra/database/auction"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestAuctionAutoClose(t *testing.T) {
	// Setup: Conectar ao Mongo (assume que o docker-compose está rodando)
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://admin:admin@localhost:27017/auctions?authSource=admin"))
	if err != nil {
		t.Fatalf("Could not connect to mongo: %v", err)
	}
	
	// Limpar coleção antes do teste para evitar sujeira
	db := client.Database("auctions")
	repo := auction.NewAuctionRepository(db)
	repo.Collection.Drop(ctx)

	// Configurar variável de ambiente para o teste (3 segundos)
	os.Setenv("AUCTION_DURATION", "3")
	defer os.Unsetenv("AUCTION_DURATION")

	// Criar objeto Auction
	auctionEntity, _ := auction_entity.CreateAuction(
		"Test Product",
		"Category Test",
		"Description Test",
		auction_entity.New,
	)

	// Executar CreateAuction
	errRest := repo.CreateAuction(ctx, auctionEntity)
	assert.Nil(t, errRest)

	// Verificação 1: O leilão deve estar ABERTO imediatamente
	var resultOpen auction.AuctionEntityMongo
	filter := bson.M{"_id": auctionEntity.Id}
	err = repo.Collection.FindOne(ctx, filter).Decode(&resultOpen)
	assert.Nil(t, err)
	assert.Equal(t, auction_entity.Active, resultOpen.Status) // 0 = Active

	// Aguardar tempo maior que a duração definida (3s + buffer)
	time.Sleep(5 * time.Second)

	// Verificação 2: O leilão deve estar FECHADO após o tempo
	var resultClosed auction.AuctionEntityMongo
	err = repo.Collection.FindOne(ctx, filter).Decode(&resultClosed)
	assert.Nil(t, err)
	assert.Equal(t, auction_entity.Completed, resultClosed.Status) // 1 = Completed
}
