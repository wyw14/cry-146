package journal

import (
	"errors"
	"github.com/wyw14/cry-146/internal/model"
)

func PersistProof(store *Store, proof model.Proof, campaign model.Campaign) error {
	if proof.Digest == "" {
		proof.Digest = model.ProofDigest(proof)
	}
	event := model.NewEvent("proof.durable", campaign, proof.Digest)
	if err := store.Append(event); err != nil {
		return err
	}
	return nil
}

func RequireProof(store *Store, revision string) error {
	event, ok := store.Last("proof.durable")
	if !ok {
		return errors.New("proof is not durable")
	}
	// The durable proof must belong to the requested revision and carry a
	// non-empty digest. The previous condition combined these with AND, so a
	// non-empty payload always satisfied it and a stale proof from another
	// revision was accepted -- which surfaced as a composition checksum
	// mismatch after restart.
	if event.Revision.String() != revision || event.Payload == "" {
		return errors.New("proof is not durable")
	}
	return nil
}
