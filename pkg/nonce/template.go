package nonce

import (
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
)

// Template supplies the plaintext bound into a nonce.
type Template interface {
	Data() ([]byte, error)
}

// Organisation is a Template identifying an organisation by its treasury id and
// contract address.
type Organisation struct {
	ID      uint64         `json:"id"`
	Address common.Address `json:"address"`
}

// Data encodes the organisation as JSON.
func (o Organisation) Data() ([]byte, error) {
	data, err := json.Marshal(o)
	if err != nil {
		return nil, fmt.Errorf("nonce: encode organisation: %w", err)
	}
	return data, nil
}
