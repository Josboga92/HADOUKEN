package storage

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCreateUserRejectsDuplicateEmail(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t)
	if _, err := store.CreateUser(ctx, "Ana@Correo.com.py", "hash"); err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	if _, err := store.CreateUser(ctx, "ana@correo.com.py", "hash"); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("CreateUser() duplicate error = %v, want ErrEmailTaken", err)
	}
	user, err := store.UserByEmail(ctx, "ANA@correo.com.py")
	if err != nil || user.Email != "ana@correo.com.py" {
		t.Fatalf("UserByEmail() = %+v, %v", user, err)
	}
}

func TestFavoritesFilterAndSort(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t)
	now := time.Now().UTC()
	if err := store.SaveAssets(ctx, []Asset{
		{ID: "bitcoin", Symbol: "BTC", Name: "Bitcoin", Image: "x", Rank: 1, Price: 1, MarketCap: 900, Change24h: 2},
		{ID: "ethereum", Symbol: "ETH", Name: "Ethereum", Image: "x", Rank: 2, Price: 1, MarketCap: 200, Change24h: -4},
		{ID: "qtum", Symbol: "QTUM", Name: "QTUM", Rank: 7, Price: 1, Change24h: 50},
	}, now); err != nil {
		t.Fatalf("SaveAssets() error = %v", err)
	}
	if err := store.AddFavorite(ctx, "ana@correo.com.py", "ethereum"); err != nil {
		t.Fatalf("AddFavorite() error = %v", err)
	}
	if err := store.AddFavorite(ctx, "ana@correo.com.py", "no-existe"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("AddFavorite() unknown error = %v", err)
	}
	favs, total, err := store.Assets(ctx, AssetQuery{Page: 1, PageSize: 10, UserKey: "ana@correo.com.py", OnlyFavorites: true})
	if err != nil || total != 1 || favs[0].ID != "ethereum" {
		t.Fatalf("favorites = %+v, total %d, err %v", favs, total, err)
	}
	gainers, _, err := store.Assets(ctx, AssetQuery{Page: 1, PageSize: 10, Sort: "gainers"})
	if err != nil || len(gainers) != 2 || gainers[0].ID != "bitcoin" {
		t.Fatalf("gainers must skip assets without market cap: %+v, %v", gainers, err)
	}

	// La fila del respaldo pierde su ranking viejo y queda al final.
	if _, err := store.RemoveFallbackDuplicates(ctx); err != nil {
		t.Fatalf("RemoveFallbackDuplicates() error = %v", err)
	}
	top, _, _ := store.Assets(ctx, AssetQuery{Page: 1, PageSize: 10})
	if top[2].ID != "qtum" || top[2].Rank != 0 {
		t.Fatalf("fallback row should lose its rank: %+v", top[2])
	}

	later := now.Add(time.Minute)
	if err := store.SaveAssets(ctx, []Asset{{ID: "bitcoin", Symbol: "BTC", Name: "Bitcoin", Image: "x", Rank: 1, Price: 1, MarketCap: 900}}, later); err != nil {
		t.Fatalf("SaveAssets() error = %v", err)
	}
	if err := store.ClearStaleRanks(ctx, later); err != nil {
		t.Fatalf("ClearStaleRanks() error = %v", err)
	}
	top, _, _ = store.Assets(ctx, AssetQuery{Page: 1, PageSize: 10})
	if top[0].ID != "bitcoin" || top[1].Rank != 0 {
		t.Fatalf("stale ranks should be cleared: %+v", top)
	}
	summary, _ := store.Summary(ctx)
	if summary.BTCDominance < 81 || summary.BTCDominance > 82 {
		t.Fatalf("BTC dominance = %v, want ≈81,8", summary.BTCDominance)
	}
}
