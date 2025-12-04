package auction

import (
	"context"
	"fmt"
	"fullcycle-auction_go/configuration/logger"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/internal_error"
	"os"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuctionEntityMongo struct {
	Id          string                          `bson:"_id"`
	ProductName string                          `bson:"product_name"`
	Category    string                          `bson:"category"`
	Description string                          `bson:"description"`
	Condition   auction_entity.ProductCondition `bson:"condition"`
	Status      auction_entity.AuctionStatus    `bson:"status"`
	Timestamp   int64                           `bson:"timestamp"`
}

type AuctionRepository struct {
	Collection *mongo.Collection
}

func NewAuctionRepository(database *mongo.Database) *AuctionRepository {
	return &AuctionRepository{
		Collection: database.Collection("auctions"),
	}
}

func (ar *AuctionRepository) CreateAuction(
	ctx context.Context,
	auctionEntity *auction_entity.Auction) *internal_error.InternalError {
	
	auctionEntityMongo := &AuctionEntityMongo{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   auctionEntity.Condition,
		Status:      auctionEntity.Status,
		Timestamp:   auctionEntity.Timestamp.Unix(),
	}

	_, err := ar.Collection.InsertOne(ctx, auctionEntityMongo)
	if err != nil {
		logger.Error("Error trying to insert auction", err)
		return internal_error.NewInternalServerError("Error trying to insert auction")
	}

	// Inicia a rotina de verificação e fechamento em background
	go ar.monitorAuctionClosing(auctionEntity.Id)

	return nil
}

// monitorAuctionClosing isola a lógica da goroutine
func (ar *AuctionRepository) monitorAuctionClosing(auctionId string) {
	duration := getAuctionDuration()
	
	// Aguarda o tempo definido
	time.Sleep(duration)

	// Contexto de background pois a request original já pode ter terminado
	ctx := context.Background()

	// Correção: O campo no mongo é "_id", não "id"
	// Correção: Usar os enums do auction_entity para status, não strings
	filter := bson.M{"_id": auctionId, "status": auction_entity.Active}
	update := bson.M{
		"$set": bson.M{
			"status": auction_entity.Completed,
		},
	}

	_, err := ar.Collection.UpdateOne(ctx, filter, update)
	if err != nil {
		logger.Error(fmt.Sprintf("Error closing auction %s automatically", auctionId), err)
	} else {
		// Log para facilitar o debug
		logger.Info(fmt.Sprintf("Auction %s closed automatically after %v", auctionId, duration))
	}
}

func getAuctionDuration() time.Duration {
	envValue := os.Getenv("AUCTION_DURATION")
	durationSeconds, err := strconv.Atoi(envValue)
	if err != nil || durationSeconds <= 0 {
		// Default fallback se não houver env var, definindo 5 minutos por segurança
		// ou curto para testes se preferir
		return 300 * time.Second 
	}
	// Usando segundos para facilitar testes, mas pode ser time.Minute
	return time.Duration(durationSeconds) * time.Second
}