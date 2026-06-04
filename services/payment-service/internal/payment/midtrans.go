package payment

import (
	"crypto/sha512"
	"fmt"

	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
)

type MidtransClient struct {
	client    snap.Client
	serverKey string
}

func NewMidtransClient(serverKey string, env string) *MidtransClient {
	mtEnv := midtrans.Sandbox
	if env == "production" {
		mtEnv = midtrans.Production
	}

	var client snap.Client
	client.New(serverKey, mtEnv)

	return &MidtransClient{client: client, serverKey: serverKey}
}

func (m *MidtransClient) CreateSnapToken(req *snap.Request) (*SnapResponse, error) {
	snapResp, err := m.client.CreateTransaction(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create Midtrans transaction: %w", err)
	}

	return &SnapResponse{
		Token:       snapResp.Token,
		RedirectURL: snapResp.RedirectURL,
	}, nil
}

func (m *MidtransClient) VerifySignature(
	orderID string,
	statusCode string,
	grossAmount string,
	incomingSignature string,
) bool {
	raw := orderID + statusCode + grossAmount + m.serverKey
	hash := sha512.Sum512([]byte(raw))
	expected := fmt.Sprintf("%x", hash)

	return expected == incomingSignature
}
