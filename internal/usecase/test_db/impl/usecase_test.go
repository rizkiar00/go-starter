package impl

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/rizkiar00/go-starter/internal/entity"
	"github.com/rizkiar00/go-starter/internal/model"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/constant"
	"github.com/rizkiar00/go-starter/pkg/customerror"
	"gorm.io/gorm"
)

type fakeRepo struct {
	rows        map[string]entity.TestTable
	created     []entity.TestTable
	updatedBy   []*string
	softDeleted []string
	lastOption  model.TestDBFindAllOption
}

func (r *fakeRepo) Create(_ context.Context, data entity.TestTable) (entity.TestTable, error) {
	r.created = append(r.created, data)
	r.rows[data.TestID] = data
	return data, nil
}

func (r *fakeRepo) FindAll(_ context.Context, option model.TestDBFindAllOption) ([]entity.TestTable, int64, error) {
	r.lastOption = option
	return nil, 0, nil
}

func (r *fakeRepo) FindByID(_ context.Context, id string) (entity.TestTable, error) {
	row, ok := r.rows[id]
	if !ok {
		return entity.TestTable{}, gorm.ErrRecordNotFound
	}
	return row, nil
}

func (r *fakeRepo) Update(_ context.Context, id string, descTest string, updatedBy *string) (entity.TestTable, error) {
	row := r.rows[id]
	row.DescTest = descTest
	r.updatedBy = append(r.updatedBy, updatedBy)
	return row, nil
}

func (r *fakeRepo) SoftDelete(_ context.Context, id string, _ string) error {
	r.softDeleted = append(r.softDeleted, id)
	return nil
}

type reserveCall struct {
	actorType string
	actorKey  string
	limits    []model.UsageLimit
}

type fakeUsage struct {
	exceeded string
	calls    []reserveCall
}

func (u *fakeUsage) Reserve(_ context.Context, _ string, actorType string, actorKey string, limits []model.UsageLimit) (string, error) {
	u.calls = append(u.calls, reserveCall{actorType, actorKey, limits})
	return u.exceeded, nil
}
func (u *fakeUsage) Count(context.Context, model.UsageFilter) (int64, error) { return 0, nil }
func (u *fakeUsage) Record(context.Context, string, string, string) error    { return nil }
func (u *fakeUsage) Delete(context.Context, string, string) error            { return nil }

type fakeCleanup struct{ runs int }

func (c *fakeCleanup) RunDailyCleanupIfDue(context.Context) { c.runs++ }

var (
	guest = model.Actor{IP: "203.0.113.9"}
	alice = model.Actor{UserID: "user-alice", Username: "alice", Role: constant.RoleUser, IP: "203.0.113.10"}
	admin = model.Actor{UserID: "user-admin", Username: "admin", Role: constant.RoleAdmin}
)

func newTestUsecase(rows ...entity.TestTable) (*usecase, *fakeRepo, *fakeUsage, *fakeCleanup) {
	cfg := config.Config{
		AppConfig: config.AppConfig{Timezone: "Asia/Jakarta"},
		JWT:       config.JWTConfig{Secret: "test-secret"},
		Quota: config.QuotaConfig{
			TestDBGuestHourlyLimit: 10,
			TestDBUserHourlyLimit:  50,
			TestDBGuestDailyLimit:  200,
			TestDBDailyLimit:       500,
			GuestDataRetentionDays: 30,
		},
	}
	repo := &fakeRepo{rows: map[string]entity.TestTable{}}
	for _, row := range rows {
		repo.rows[row.TestID] = row
	}
	usage := &fakeUsage{}
	cleanup := &fakeCleanup{}
	return New(cfg, repo, usage, cleanup), repo, usage, cleanup
}

func ptr(value string) *string { return &value }

func assertError(t *testing.T, err error, status int, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %d %s, got no error", status, code)
	}
	customErr := customerror.From(err)
	if customErr.HTTPStatus != status || customErr.Code != code {
		t.Fatalf("expected %d %s, got %d %s (%s)", status, code, customErr.HTTPStatus, customErr.Code, customErr.Message)
	}
}

func TestValidateDescTest(t *testing.T) {
	tests := []struct {
		name    string
		value   *string
		want    string
		wantErr bool
	}{
		{name: "missing", value: nil, wantErr: true},
		{name: "blank", value: ptr("   "), wantErr: true},
		{name: "trimmed", value: ptr("  hello  "), want: "hello"},
		{name: "255 multibyte characters fit", value: ptr(strings.Repeat("é", 255)), want: strings.Repeat("é", 255)},
		{name: "256 characters is too long", value: ptr(strings.Repeat("a", 256)), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validateDescTest(tt.value)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("got %q, %v; want %q, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestGuestCreateIsAnonymousAndUsesGuestQuotas(t *testing.T) {
	uc, repo, usage, cleanup := newTestUsecase()

	response, err := uc.Create(context.Background(), guest, model.CreateTestDBRequest{DescTest: ptr(" hi ")})

	if err != nil {
		t.Fatal(err)
	}
	if len(repo.created) != 1 || repo.created[0].CreatedBy != nil || repo.created[0].DescTest != "hi" {
		t.Fatalf("unexpected created row: %+v", repo.created)
	}
	if response.CanDelete {
		t.Fatal("guests must not be offered delete")
	}
	if len(usage.calls) != 1 {
		t.Fatalf("expected one quota reservation, got %d", len(usage.calls))
	}
	call := usage.calls[0]
	if call.actorType != constant.ActorTypeGuest || !strings.HasPrefix(call.actorKey, "ip:") || strings.Contains(call.actorKey, "203.0.113.9") {
		t.Fatalf("guest must be keyed by hashed IP, got %+v", call)
	}
	names := []string{}
	for _, limit := range call.limits {
		names = append(names, limit.Name)
	}
	if strings.Join(names, ",") != "guest_hourly,guest_daily,daily" {
		t.Fatalf("unexpected guest limits: %v", names)
	}
	if call.limits[0].Max != 10 || call.limits[1].Max != 200 || call.limits[2].Max != 500 {
		t.Fatalf("unexpected guest limit values: %+v", call.limits)
	}
	if cleanup.runs != 1 {
		t.Fatalf("expected lazy cleanup to be triggered once, got %d", cleanup.runs)
	}
}

func TestQuotaErrors(t *testing.T) {
	tests := []struct {
		exceeded string
		code     string
	}{
		{limitGuestHourly, constant.CodeGuestLimit},
		{limitGuestDaily, constant.CodeGuestLimit},
		{limitUserHourly, constant.CodeTooManyRequests},
		{limitDaily, constant.CodeTooManyRequests},
	}
	for _, tt := range tests {
		t.Run(tt.exceeded, func(t *testing.T) {
			uc, repo, usage, _ := newTestUsecase()
			usage.exceeded = tt.exceeded

			_, err := uc.Create(context.Background(), guest, model.CreateTestDBRequest{DescTest: ptr("hi")})

			assertError(t, err, http.StatusTooManyRequests, tt.code)
			if len(repo.created) != 0 {
				t.Fatal("nothing may be written once a limit is reached")
			}
		})
	}
}

func TestUserQuotaIsPerAccount(t *testing.T) {
	uc, _, usage, _ := newTestUsecase()

	if _, err := uc.Create(context.Background(), alice, model.CreateTestDBRequest{DescTest: ptr("hi")}); err != nil {
		t.Fatal(err)
	}

	call := usage.calls[0]
	if call.actorType != constant.ActorTypeUser || call.actorKey != "user:user-alice" {
		t.Fatalf("unexpected user reservation: %+v", call)
	}
	if len(call.limits) != 2 || call.limits[0].Name != limitUserHourly || call.limits[0].Max != 50 || call.limits[1].Name != limitDaily {
		t.Fatalf("unexpected user limits: %+v", call.limits)
	}
}

func TestAdminIsNotLimited(t *testing.T) {
	uc, _, usage, _ := newTestUsecase()

	if _, err := uc.Create(context.Background(), admin, model.CreateTestDBRequest{DescTest: ptr("hi")}); err != nil {
		t.Fatal(err)
	}
	if len(usage.calls) != 0 {
		t.Fatalf("admins must not be counted, got %d reservations", len(usage.calls))
	}
}

func TestGuestEditsGuestRowsAnonymously(t *testing.T) {
	uc, repo, usage, _ := newTestUsecase(entity.TestTable{TestID: "r1", DescTest: "old"})

	if _, err := uc.Update(context.Background(), guest, "r1", model.UpdateTestDBRequest{DescTest: ptr("new")}); err != nil {
		t.Fatal(err)
	}
	if len(repo.updatedBy) != 1 || repo.updatedBy[0] != nil {
		t.Fatalf("guest edits must record updated_by as NULL, got %v", repo.updatedBy)
	}
	if len(usage.calls) != 1 {
		t.Fatal("an edit must count against the quota")
	}
}

func TestAccessRules(t *testing.T) {
	aliceRow := entity.TestTable{TestID: "alice-row", CreatedBy: ptr("user-alice")}
	bobRow := entity.TestTable{TestID: "bob-row", CreatedBy: ptr("user-bob")}
	guestRow := entity.TestTable{TestID: "guest-row"}

	tests := []struct {
		name   string
		actor  model.Actor
		rowID  string
		access bool
	}{
		{name: "guest reaches guest rows", actor: guest, rowID: "guest-row", access: true},
		{name: "guest cannot reach a user's row", actor: guest, rowID: "alice-row"},
		{name: "user reaches guest rows", actor: alice, rowID: "guest-row", access: true},
		{name: "user reaches own rows", actor: alice, rowID: "alice-row", access: true},
		{name: "user cannot reach another user's row", actor: alice, rowID: "bob-row"},
		{name: "admin reaches every row", actor: admin, rowID: "bob-row", access: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, repo, usage, _ := newTestUsecase(aliceRow, bobRow, guestRow)
			ctx := context.Background()

			_, findErr := uc.FindByID(ctx, tt.actor, tt.rowID)
			_, updateErr := uc.Update(ctx, tt.actor, tt.rowID, model.UpdateTestDBRequest{DescTest: ptr("new")})

			if tt.access {
				if findErr != nil || updateErr != nil {
					t.Fatalf("expected access, got find %v, update %v", findErr, updateErr)
				}
				return
			}
			// A row the caller may not reach looks exactly like a missing one.
			assertError(t, findErr, http.StatusNotFound, constant.CodeNotFound)
			assertError(t, updateErr, http.StatusNotFound, constant.CodeNotFound)
			if len(repo.updatedBy) != 0 || len(usage.calls) != 0 {
				t.Fatal("a refused edit must not write or use quota")
			}
		})
	}
}

func TestUpdateMissingRowDoesNotUseQuota(t *testing.T) {
	uc, _, usage, _ := newTestUsecase()

	_, err := uc.Update(context.Background(), guest, "missing", model.UpdateTestDBRequest{DescTest: ptr("new")})

	assertError(t, err, http.StatusNotFound, constant.CodeNotFound)
	if len(usage.calls) != 0 {
		t.Fatal("a 404 must not use quota")
	}
}

func TestDeleteRules(t *testing.T) {
	aliceRow := entity.TestTable{TestID: "alice-row", CreatedBy: ptr("user-alice")}
	bobRow := entity.TestTable{TestID: "bob-row", CreatedBy: ptr("user-bob")}
	guestRow := entity.TestTable{TestID: "guest-row"}

	tests := []struct {
		name   string
		actor  model.Actor
		rowID  string
		status int
		code   string
	}{
		{name: "guest cannot delete", actor: guest, rowID: "guest-row", status: http.StatusUnauthorized, code: constant.CodeUnauthorized},
		{name: "user deletes own row", actor: alice, rowID: "alice-row"},
		{name: "user deletes a guest row", actor: alice, rowID: "guest-row"},
		{name: "user cannot delete another user's row", actor: alice, rowID: "bob-row", status: http.StatusNotFound, code: constant.CodeNotFound},
		{name: "admin deletes any row", actor: admin, rowID: "bob-row"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, repo, usage, _ := newTestUsecase(aliceRow, bobRow, guestRow)

			err := uc.Delete(context.Background(), tt.actor, tt.rowID)

			if tt.status != 0 {
				assertError(t, err, tt.status, tt.code)
				if len(repo.softDeleted) != 0 || len(usage.calls) != 0 {
					t.Fatal("a refused delete must not delete or use quota")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(repo.softDeleted) != 1 || repo.softDeleted[0] != tt.rowID {
				t.Fatalf("expected soft delete of %s, got %v", tt.rowID, repo.softDeleted)
			}
		})
	}
}

func TestCanDeleteFlag(t *testing.T) {
	aliceRow := entity.TestTable{TestID: "r1", CreatedBy: ptr("user-alice")}
	guestRow := entity.TestTable{TestID: "r2"}
	if toResponse(aliceRow, guest).CanDelete || !toResponse(aliceRow, alice).CanDelete || !toResponse(aliceRow, admin).CanDelete {
		t.Fatal("can_delete on a user's row must be true only for the owner and admins")
	}
	if toResponse(guestRow, guest).CanDelete || !toResponse(guestRow, alice).CanDelete {
		t.Fatal("can_delete on a guest row must be true for signed-in callers only")
	}
}

func TestUpdaterNameIsHiddenFromOthers(t *testing.T) {
	row := entity.TestTable{TestID: "r1", UpdatedBy: ptr("user-bob"), UpdatedByUsername: ptr("bob")}
	bob := model.Actor{UserID: "user-bob", Username: "bob", Role: constant.RoleUser}

	for _, actor := range []model.Actor{guest, alice} {
		response := toResponse(row, actor)
		if response.UpdatedBy != nil || !response.UpdatedByHidden {
			t.Fatalf("%q must not see the updater's name, got %+v", actor.Username, response)
		}
	}
	for _, actor := range []model.Actor{bob, admin} {
		response := toResponse(row, actor)
		if response.UpdatedBy == nil || *response.UpdatedBy != "bob" || response.UpdatedByHidden {
			t.Fatalf("%q must see the updater's name, got %+v", actor.Username, response)
		}
	}

	guestEdit := toResponse(entity.TestTable{TestID: "r2", UpdatedAt: &time.Time{}}, alice)
	if guestEdit.UpdatedBy != nil || guestEdit.UpdatedByHidden {
		t.Fatalf("a guest edit must read as a guest, got %+v", guestEdit)
	}
}

func TestListVisibility(t *testing.T) {
	tests := []struct {
		name  string
		actor model.Actor
		mine  bool
		want  *model.TestDBCreators
	}{
		{name: "guest sees guest rows", actor: guest, want: &model.TestDBCreators{Guests: true}},
		{name: "user sees guest rows and own", actor: alice, want: &model.TestDBCreators{Guests: true, UserID: "user-alice"}},
		{name: "user mine filter", actor: alice, mine: true, want: &model.TestDBCreators{UserID: "user-alice"}},
		{name: "admin sees every row", actor: admin, want: nil},
		{name: "admin mine filter", actor: admin, mine: true, want: &model.TestDBCreators{UserID: "user-admin"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, repo, _, _ := newTestUsecase()

			if _, err := uc.FindAll(context.Background(), tt.actor, model.TestDBListRequest{Mine: tt.mine}); err != nil {
				t.Fatal(err)
			}
			got := repo.lastOption.Creators
			if (got == nil) != (tt.want == nil) || (got != nil && *got != *tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
			if repo.lastOption.OrderBy != constant.OrderByCreatedAt || repo.lastOption.OrderDir != constant.OrderDirDesc {
				t.Fatalf("default order must be newest first, got %+v", repo.lastOption)
			}
		})
	}

	uc, _, _, _ := newTestUsecase()
	_, err := uc.FindAll(context.Background(), guest, model.TestDBListRequest{Mine: true})
	assertError(t, err, http.StatusUnauthorized, constant.CodeUnauthorized)
}

func TestGuestKeyGroupsIPv6By64(t *testing.T) {
	uc, _, _, _ := newTestUsecase()
	q := uc.quota

	if q.guestKey("2001:db8:1:2::1") != q.guestKey("2001:db8:1:2:ffff::9") {
		t.Fatal("addresses in the same /64 must share a quota")
	}
	if q.guestKey("2001:db8:1:2::1") == q.guestKey("2001:db8:1:3::1") {
		t.Fatal("different /64 networks must not share a quota")
	}
	if q.guestKey("203.0.113.1") == q.guestKey("203.0.113.2") {
		t.Fatal("different IPv4 addresses must not share a quota")
	}
}

func TestDailyLimitsResetAtMidnightJakarta(t *testing.T) {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}

	// 17:30 UTC is 00:30 the next day in Jakarta (UTC+7).
	now := time.Date(2026, 12, 3, 17, 30, 0, 0, time.UTC)
	want := time.Date(2026, 12, 3, 17, 0, 0, 0, time.UTC)

	if got := startOfDay(now, jakarta); !got.Equal(want) {
		t.Fatalf("got %s, want %s", got.UTC(), want)
	}
}
