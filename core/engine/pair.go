package engine

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrNameTaken means another paired client already has the name.
var ErrNameTaken = errors.New("another device already has this name")

// ErrPairUnfinished means the device did not come back after its PIN was
// entered. The PIN was wrong, or the engine knew the device already and kept it as
// it was.
var ErrPairUnfinished = errors.New("the device did not finish connecting. If it was connected before, it may already work again. Otherwise check the digits it shows now, and try again")

var pinPattern = regexp.MustCompile(`^[0-9]{4}$`)

// PairRequest describes a client waiting to pair.
type PairRequest struct {
	PIN  string `json:"pin"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// Validate checks the request and normalizes the name.
func (r *PairRequest) Validate() (Perm, error) {
	if !pinPattern.MatchString(r.PIN) {
		return 0, errors.New("the PIN must be the 4 digits Moonlight shows")
	}
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" || utf8.RuneCountInString(r.Name) > 64 {
		return 0, errors.New("the name is required and must be at most 64 characters")
	}
	return RolePerm(r.Role)
}

// pairWait is how long a device has to finish pairing after the engine took
// its PIN. It usually needs less than a second.
var pairWait = 15 * time.Second

// Pair completes a pending Moonlight pairing and applies the role's
// permissions. The name must not already belong to a paired client. A client
// that cannot be given its permissions is unpaired again, so that the owner can
// start over.
func Pair(ctx context.Context, a *Admin, r PairRequest) (Client, error) {
	perm, err := r.Validate()
	if err != nil {
		return Client{}, err
	}
	before, err := a.Clients(ctx)
	if err != nil {
		return Client{}, err
	}
	if slices.ContainsFunc(before, func(c Client) bool { return strings.EqualFold(c.Name, r.Name) }) {
		return Client{}, ErrNameTaken
	}
	if err := a.SubmitPIN(ctx, r.PIN, r.Name); err != nil {
		return Client{}, err
	}
	c, err := newClient(ctx, a, before)
	if err != nil {
		return Client{}, err
	}
	err = a.SetPerm(ctx, c.UUID, perm)
	if err == nil && c.Name != r.Name {
		err = a.SetName(ctx, c.UUID, r.Name)
	}
	if err != nil {
		return Client{}, errors.Join(err, a.Unpair(context.WithoutCancel(ctx), c.UUID))
	}
	c.Name, c.Perm = r.Name, perm
	return c, nil
}

// newClient waits for a client that is not in before. The engine answers for
// the PIN before the device has checked it and come back.
func newClient(ctx context.Context, a *Admin, before []Client) (Client, error) {
	ctx, cancel := context.WithTimeout(ctx, pairWait)
	defer cancel()
	for {
		now, err := a.Clients(ctx)
		if err != nil && ctx.Err() == nil {
			return Client{}, err
		}
		for _, c := range now {
			if !slices.ContainsFunc(before, func(b Client) bool { return b.UUID == c.UUID }) {
				return c, nil
			}
		}
		select {
		case <-ctx.Done():
			return Client{}, ErrPairUnfinished
		case <-time.After(200 * time.Millisecond):
		}
	}
}
