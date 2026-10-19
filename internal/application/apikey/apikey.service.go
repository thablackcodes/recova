package apikey

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"recova/internal/application/apikey/dtos"
	domain "recova/internal/domain/apikey"
)

type APIKeyService interface {
	Create(ctx context.Context, merchantID string, req dtos.CreateRequest) (*dtos.CreateResponse, error)
	List(ctx context.Context, merchantID string) ([]dtos.KeyResponse, error)
	Revoke(ctx context.Context, merchantID, id string) (*dtos.KeyResponse, error)
	Resolve(ctx context.Context, token string) (*domain.Key, error)
	ResolveMerchantID(ctx context.Context, token string) (string, error)
}

type Dependencies struct {
	Repo domain.Repository
}

type apiKeyService struct {
	repo domain.Repository
}

func NewAPIKeyService(deps Dependencies) APIKeyService {
	return &apiKeyService{repo: deps.Repo}
}

func (s *apiKeyService) Create(ctx context.Context, merchantID string, req dtos.CreateRequest) (*dtos.CreateResponse, error) {
	if merchantID == "" {
		return nil, fmt.Errorf("merchant id is required")
	}
	scopes := req.Scopes
	if len(scopes) == 0 {
		scopes = []string{"read"}
	}
	for _, scope := range scopes {
		if scope != "read" && scope != "write" {
			return nil, fmt.Errorf("unknown scope %q", scope)
		}
	}
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	token := "rcv_" + base64.RawURLEncoding.EncodeToString(buf)
	prefix := token
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	k := &domain.Key{MerchantID: merchantID, Label: strings.TrimSpace(req.Label), Prefix: prefix, Scopes: scopes}
	saved, err := s.repo.Create(ctx, k, HashToken(token))
	if err != nil {
		return nil, err
	}
	return &dtos.CreateResponse{Key: dtos.FromKey(saved), Token: token}, nil
}

func (s *apiKeyService) List(ctx context.Context, merchantID string) ([]dtos.KeyResponse, error) {
	keys, err := s.repo.List(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	return dtos.FromKeys(keys), nil
}

func (s *apiKeyService) Revoke(ctx context.Context, merchantID, id string) (*dtos.KeyResponse, error) {
	key, err := s.repo.Revoke(ctx, merchantID, id)
	if err != nil {
		return nil, err
	}
	if key == nil {
		return nil, nil
	}
	resp := dtos.FromKey(key)
	return &resp, nil
}

func (s *apiKeyService) Resolve(ctx context.Context, token string) (*domain.Key, error) {
	return s.repo.Resolve(ctx, HashToken(token))
}

func (s *apiKeyService) ResolveMerchantID(ctx context.Context, token string) (string, error) {
	k, err := s.Resolve(ctx, token)
	if err != nil {
		return "", err
	}
	return k.MerchantID, nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
