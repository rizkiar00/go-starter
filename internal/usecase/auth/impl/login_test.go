package impl

import (
	"context"
	"net/http"
	"testing"

	"github.com/rizkiar00/go-starter/internal/entity"
	"github.com/rizkiar00/go-starter/internal/model"
	userRepo "github.com/rizkiar00/go-starter/internal/repository/db/user"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/constant"
	"github.com/rizkiar00/go-starter/pkg/customerror"
	"github.com/rizkiar00/go-starter/pkg/token"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// fakeUserRepo implements only FindByUsername; any other call panics through
// the nil embedded interface, which would flag an unexpected repository use.
type fakeUserRepo struct {
	userRepo.Repository
	users map[string]entity.User
	calls int
}

func (r *fakeUserRepo) FindByUsername(_ context.Context, username string) (entity.User, error) {
	r.calls++
	user, ok := r.users[username]
	if !ok {
		return entity.User{}, gorm.ErrRecordNotFound
	}
	return user, nil
}

type fakeAttempts struct {
	blocked  bool
	failures int
	resets   int
}

func (f *fakeAttempts) Blocked(context.Context, string) bool  { return f.blocked }
func (f *fakeAttempts) RecordFailure(context.Context, string) { f.failures++ }
func (f *fakeAttempts) Reset(context.Context, string)         { f.resets++ }

const testPassword = "correct-password"

func newLoginUsecase(t *testing.T, users ...entity.User) (*usecase, *fakeUserRepo, *fakeAttempts) {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	repo := &fakeUserRepo{users: map[string]entity.User{}}
	for _, user := range users {
		user.PasswordHash = string(hash)
		repo.users[user.Username] = user
	}

	cfg := config.Config{JWT: config.JWTConfig{Secret: "test-secret", ExpiresInSeconds: 60}}
	attempts := &fakeAttempts{}
	uc := New(cfg, repo, nil, token.New(cfg), token.NewBlacklist(nil), attempts, nil)
	return uc, repo, attempts
}

func assertError(t *testing.T, err error, status int, message string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected %d %q, got no error", status, message)
	}
	customErr := customerror.From(err)
	if customErr.HTTPStatus != status || customErr.Message != message {
		t.Fatalf("expected %d %q, got %d %q", status, message, customErr.HTTPStatus, customErr.Message)
	}
}

func TestLoginUnknownUsernameLooksLikeWrongPassword(t *testing.T) {
	uc, _, attempts := newLoginUsecase(t)

	_, err := uc.Login(context.Background(), model.LoginRequest{Username: "ghost", Password: testPassword})

	assertError(t, err, http.StatusUnauthorized, constant.MessageInvalidAuthCredential)
	if attempts.failures != 1 {
		t.Fatalf("expected 1 recorded failure, got %d", attempts.failures)
	}
}

func TestLoginWrongPasswordDoesNotRevealUnverifiedEmail(t *testing.T) {
	uc, _, attempts := newLoginUsecase(t, entity.User{Username: "pending", IsActive: false, EmailVerified: false})

	_, err := uc.Login(context.Background(), model.LoginRequest{Username: "pending", Password: "wrong-password"})

	assertError(t, err, http.StatusUnauthorized, constant.MessageInvalidAuthCredential)
	if attempts.failures != 1 {
		t.Fatalf("expected 1 recorded failure, got %d", attempts.failures)
	}
}

func TestLoginCorrectPasswordReportsUnverifiedEmail(t *testing.T) {
	uc, _, attempts := newLoginUsecase(t, entity.User{Username: "pending", IsActive: false, EmailVerified: false})

	_, err := uc.Login(context.Background(), model.LoginRequest{Username: "pending", Password: testPassword})

	assertError(t, err, http.StatusUnauthorized, constant.MessageEmailNotVerified)
	if attempts.failures != 0 {
		t.Fatalf("a correct password must not count as a failure, got %d", attempts.failures)
	}
}

func TestLoginSuccessResetsFailures(t *testing.T) {
	uc, _, attempts := newLoginUsecase(t, entity.User{UserID: "u-1", Username: "rizki", Role: "user", IsActive: true, EmailVerified: true})

	response, err := uc.Login(context.Background(), model.LoginRequest{Username: " rizki ", Password: testPassword})

	if err != nil {
		t.Fatalf("expected login to succeed, got %v", err)
	}
	if response.AccessToken == "" || response.TokenType != constant.TokenTypeBearer {
		t.Fatalf("unexpected login response: %+v", response)
	}
	if attempts.resets != 1 {
		t.Fatalf("expected failures to be reset once, got %d", attempts.resets)
	}
}

func TestLoginBlockedSkipsPasswordCheck(t *testing.T) {
	uc, repo, attempts := newLoginUsecase(t, entity.User{Username: "rizki", IsActive: true, EmailVerified: true})
	attempts.blocked = true

	_, err := uc.Login(context.Background(), model.LoginRequest{Username: "rizki", Password: testPassword})

	assertError(t, err, http.StatusTooManyRequests, constant.MessageLoginTooManyAttempts)
	if repo.calls != 0 {
		t.Fatalf("a blocked username must not reach the repository, got %d calls", repo.calls)
	}
}
