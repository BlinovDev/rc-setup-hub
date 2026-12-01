package setups

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/BlinovDev/rc-setup-hub/backend/internal/auth"
	"github.com/BlinovDev/rc-setup-hub/backend/internal/chassis"
	"github.com/BlinovDev/rc-setup-hub/backend/internal/config"
	"github.com/BlinovDev/rc-setup-hub/backend/internal/users"
	"github.com/BlinovDev/rc-setup-hub/backend/internal/web"
	"github.com/go-chi/chi/v5"
)

func TestMotorPositionSearchHTTP(t *testing.T) {
	f := newSearchFixture(t)
	ctx := context.Background()
	front, rear := chassis.MotorFront, chassis.MotorRear
	if _, err := f.catalog.UpdateModel(ctx, f.rd.ID, f.rd.Name, &front, chassis.Transmission{}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.catalog.UpdateModel(ctx, f.sd.ID, f.sd.Name, &rear, chassis.Transmission{}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO friendships(requester_id,addressee_id,status) VALUES($1,$2,'accepted')`, f.owner.ID, f.friend.ID); err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"pending", "rejected"} {
		record, err := f.service.Create(ctx, f.owner.ID, CreateInput{Title: status, ChassisModelID: &f.rd.ID, Visibility: Public, Data: &DataV1{}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.pool.Exec(ctx, `UPDATE setups SET moderation_status=$2 WHERE id=$1`, record.ID, status); err != nil {
			t.Fatal(err)
		}
	}
	provider := &fakeGoogle{}
	cfg := config.Auth{AppURL: &url.URL{Scheme: "http", Host: "localhost:5173"}, GoogleRedirectURL: "http://localhost:8080/auth/google/callback", SessionSecret: bytes.Repeat([]byte("m"), 32), SameSite: http.SameSiteLaxMode}
	authentication := auth.NewHandler(cfg, provider, users.NewService(users.NewRepository(f.pool)))
	router := web.NewRouter(slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)), f.pool.Ping)
	h := NewHandler(f.service)
	authentication.RegisterWithPublic(router, []func(chi.Router){h.RegisterPublicAPI}, h.RegisterPrivateAPI)
	accounts := []*http.Cookie{nil}
	for i, u := range []users.User{f.owner, f.friend, f.other} {
		provider.identity = users.Identity{Subject: []string{"search-owner", "search-friend", "search-other"}[i], Email: u.Email, Name: u.Nickname}
		accounts = append(accounts, login(t, router))
	}
	search := func(path string, cookie *http.Cookie) SearchPage {
		t.Helper()
		w := request(router, "GET", path, "", cookie)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
		var page SearchPage
		if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		return page
	}
	for i, cookie := range accounts {
		page := search("/api/v1/setups/search", cookie)
		if len(page.Items) != 4 {
			t.Fatal("unfiltered changed", i, page)
		}
		for _, tc := range []struct {
			query string
			ids   []string
		}{
			{"motor_position=front", []string{f.public[0].ID}},
			{"motor_position=rear", []string{f.public[1].ID}},
			{"motor_position=front&q=Carpet&brand_id=" + f.yokomo.ID + "&model_id=" + f.rd.ID, []string{f.public[0].ID}},
			{"motor_position=rear&model_id=" + f.rd.ID, []string{}},
			{"motor_position=front&brand_id=" + f.mst.ID, []string{}},
		} {
			page = search("/api/v1/setups/search?"+tc.query, cookie)
			ids := []string{}
			for _, s := range page.Items {
				ids = append(ids, s.ID)
			}
			if !reflect.DeepEqual(ids, tc.ids) {
				t.Fatal(i, tc.query, ids, tc.ids)
			}
		}
		visible := search("/api/v1/setups/visible?motor_position=front", cookie)
		want := []int{1, 5, 4, 1}[i]
		if len(visible.Items) != want {
			t.Fatal("visible policy", i, len(visible.Items), want)
		}
		for _, bad := range []string{"", "mid", "FRONT", "front&motor_position=rear", "%20front"} {
			w := request(router, "GET", "/api/v1/setups/search?motor_position="+bad, "", cookie)
			if w.Code != 400 {
				t.Fatal("bad filter", bad, w.Code)
			}
		}
	}
	// Catalog activation affects selection, not historical search eligibility.
	if _, err := f.catalog.SetModelActive(ctx, f.rd.ID, false); err != nil {
		t.Fatal(err)
	}
	if len(search("/api/v1/setups/search?motor_position=front", nil).Items) != 1 {
		t.Fatal("inactive model excluded")
	}
	if _, err := f.catalog.SetBrandActive(ctx, f.yokomo.ID, false); err != nil {
		t.Fatal(err)
	}
	if len(search("/api/v1/setups/search?motor_position=front", nil).Items) != 1 {
		t.Fatal("inactive brand excluded")
	}
	var before string
	if err := f.pool.QueryRow(ctx, `SELECT to_jsonb(s)::text FROM setups s WHERE id=$1`, f.public[0].ID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if _, err := f.catalog.UpdateModel(ctx, f.rd.ID, f.rd.Name, &rear, chassis.Transmission{}); err != nil {
		t.Fatal(err)
	}
	if len(search("/api/v1/setups/search?motor_position=front", nil).Items) != 0 || len(search("/api/v1/setups/search?motor_position=rear", nil).Items) != 2 {
		t.Fatal("catalog edit not inherited")
	}
	var after string
	if err := f.pool.QueryRow(ctx, `SELECT to_jsonb(s)::text FROM setups s WHERE id=$1`, f.public[0].ID).Scan(&after); err != nil || before != after {
		t.Fatal("setup rewritten", err)
	}
	if _, err := f.catalog.UpdateModel(ctx, f.rd.ID, f.rd.Name, nil, chassis.Transmission{}); err != nil {
		t.Fatal(err)
	}
	if len(search("/api/v1/setups/search?motor_position=rear", nil).Items) != 1 {
		t.Fatal("cleared position still matches")
	}
	// Interleaved eligible/ineligible rows exercise filtering before keyset LIMIT.
	if _, err := f.pool.Exec(ctx, `INSERT INTO setups(owner_id,chassis_model_id,title,visibility,moderation_status,data,created_at)
 SELECT $1::uuid,CASE WHEN n%2=0 THEN $2::uuid ELSE NULL END,'Page '||n,'public','approved','{}','2030-01-01'::timestamptz+n*interval '1 second' FROM generate_series(1,12) n`, f.owner.ID, f.sd.ID); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	path := "/api/v1/setups/search?motor_position=rear&limit=2"
	var previous *SearchItem
	for {
		page := search(path, nil)
		if page.NextCursor != nil && len(page.Items) != 2 {
			t.Fatal("filtered after pagination")
		}
		for _, item := range page.Items {
			if seen[item.ID] {
				t.Fatal("duplicate cursor row")
			}
			seen[item.ID] = true
			if item.ChassisModelID == nil || *item.ChassisModelID != f.sd.ID {
				t.Fatal("custom matched")
			}
			if previous != nil && (previous.CreatedAt.Before(item.CreatedAt) || (previous.CreatedAt.Equal(item.CreatedAt) && previous.ID < item.ID)) {
				t.Fatal("ordering changed")
			}
			v := item
			previous = &v
		}
		if page.NextCursor == nil {
			break
		}
		path = "/api/v1/setups/search?motor_position=rear&limit=2&cursor=" + url.QueryEscape(*page.NextCursor)
	}
	if len(seen) != 7 {
		t.Fatal("lost filtered records", len(seen))
	}
	w := request(router, "POST", "/api/v1/setups", `{"title":"Override","visibility":"private","motor_position":"front","data":{}}`, accounts[1])
	if w.Code != 400 || strings.Contains(w.Body.String(), "SQLSTATE") {
		t.Fatal("user override accepted", w.Code, w.Body)
	}
	w = request(router, "PATCH", "/api/v1/setups/"+f.public[0].ID, `{"motor_position":"rear"}`, accounts[1])
	if w.Code != 400 {
		t.Fatal("user edit override accepted", w.Code, w.Body)
	}

}
