//go:build integration

package gameimpl_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"gacha_srv/app/play/play"

	_ "github.com/go-sql-driver/mysql"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type lifecycleMode struct {
	mode   string
	config string
	prizes []*play.PlayPoolPrize
	table  string
}

func TestPlayPoolLifecycle(t *testing.T) {
	rpcAddr := os.Getenv("PLAY_IT_RPC")
	dsn := os.Getenv("PLAY_IT_DSN")
	if rpcAddr == "" || dsn == "" {
		t.Skip("set PLAY_IT_RPC and PLAY_IT_DSN to run the integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "x-operator-id", "424242")
	conn, err := grpc.NewClient(rpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("grpc client: %v", err)
	}
	defer conn.Close()
	cli := play.NewPlayClient(conn)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("mysql: %v", err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("mysql ping: %v", err)
	}

	modes := []lifecycleMode{
		{
			mode:   "memorymatch",
			config: `{"followGlobal":true,"roundsPerPurchase":3,"maxPairCount":3,"patternWeights":[1,1,1,1,1,1,1,1,1],"facePresets":[],"backPresets":[]}`,
			prizes: []*play.PlayPoolPrize{
				{PrizeIndex: 0, PrizeGrade: "PairCard", PrizeType: 1, Name: "谢谢参与", TargetValue: 0, Weight: 1, Quantity: -1},
				{PrizeIndex: 1, PrizeGrade: "PairCard", PrizeType: 1, Name: "积分奖", TargetValue: 3, Weight: 1, Quantity: 10, IsPrize: true, PointsAmount: 100},
			},
			table: "memory_match_configs",
		},
		{
			mode:   "gashapon",
			config: `{}`,
			prizes: []*play.PlayPoolPrize{
				{PrizeIndex: 0, PrizeGrade: "C", PrizeType: 1, Name: "C赏", Weight: 3, Quantity: 10, IsPrize: true, PointsAmount: 10},
				{PrizeIndex: 1, PrizeGrade: "Last", PrizeType: 1, Name: "Last赏", SpecialKind: "LAST", Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
				{PrizeIndex: 2, PrizeGrade: "Lucky", PrizeType: 1, Name: "阶段Lucky", SpecialKind: "LUCKY", TargetValue: 1, Weight: 1, Quantity: 1, IsPrize: true, PointsAmount: 50},
			},
			table: "gashapon_configs",
		},
		{
			mode:   "fullcar",
			config: `{"seatCount":4}`,
			prizes: []*play.PlayPoolPrize{
				{PrizeIndex: 0, PrizeGrade: "A", PrizeType: 1, Name: "普通奖", Weight: 1, Quantity: 4, IsPrize: true, CashFen: 100},
				{PrizeIndex: 1, PrizeGrade: "S", PrizeType: 1, Name: "结算奖", SpecialKind: "SETTLEMENT", TargetValue: 1, Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
			},
			table: "full_car_configs",
		},
		{
			mode:   "combochain",
			config: `{"ticketsPerCar":2,"totalCars":10,"tierTriggerProbabilityBps":300}`,
			prizes: []*play.PlayPoolPrize{
				{PrizeIndex: 0, PrizeGrade: "G", PrizeType: 1, Name: "全局奖", SpecialKind: "GLOBAL", TargetValue: 0, Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
			},
			table: "combo_chain_configs",
		},
		{
			mode:   "dig",
			config: `{"cellCount":9}`,
			prizes: []*play.PlayPoolPrize{
				{PrizeIndex: 0, PrizeGrade: "A", PrizeType: 1, Name: "格0", TargetValue: 0, Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
			},
			table: "dig_box_configs",
		},
		{
			mode:   "groupbuy",
			config: `{"targetBetCount":3,"perBetAwardLimit":0}`,
			prizes: []*play.PlayPoolPrize{
				{PrizeIndex: 0, PrizeGrade: "A", PrizeType: 1, Name: "普通奖", Weight: 1, Quantity: 3, IsPrize: true, CashFen: 100},
				{PrizeIndex: 1, PrizeGrade: "L", PrizeType: 1, Name: "幸运奖", SpecialKind: "LUCKY", Weight: 1, Quantity: 1, IsPrize: true, CashFen: 100},
			},
			table: "group_buy_configs",
		},
	}

	for _, tc := range modes {
		tc := tc
		t.Run(tc.mode, func(t *testing.T) {
			poolID := createPool(t, ctx, cli, tc)
			cleaned := false
			defer func() {
				if cleaned {
					return
				}
				_, _ = cli.VoidPlayPool(ctx, &play.VoidPlayPoolReq{PoolId: poolID, Reason: "integration cleanup"})
				_, _ = cli.DeleteAdminPlayPools(ctx, &play.DeleteAdminPlayPoolsReq{PoolIds: []int64{poolID}})
			}()

			if _, err := cli.PublishPlayPool(ctx, &play.PublishPlayPoolReq{PoolId: poolID}); err != nil {
				t.Fatalf("publish: %v", err)
			}
			assertRuntimeStatus(t, ctx, db, tc.table, poolID, 1, "publish")
			assertInList(t, ctx, cli, poolID, true, "publish")
			if tc.mode == "gashapon" {
				assertGashaponDetail(t, ctx, cli, poolID)
			}

			if _, err := cli.RetirePlayPool(ctx, &play.RetirePlayPoolReq{PoolId: poolID}); err != nil {
				t.Fatalf("retire: %v", err)
			}
			assertRuntimeStatus(t, ctx, db, tc.table, poolID, 0, "retire")
			assertInList(t, ctx, cli, poolID, false, "retire")

			if _, err := cli.PublishPlayPool(ctx, &play.PublishPlayPoolReq{PoolId: poolID}); err != nil {
				t.Fatalf("republish: %v", err)
			}
			assertRuntimeStatus(t, ctx, db, tc.table, poolID, 1, "republish")

			if _, err := cli.VoidPlayPool(ctx, &play.VoidPlayPoolReq{PoolId: poolID, Reason: "integration test"}); err != nil {
				t.Fatalf("void: %v", err)
			}
			assertRuntimeStatus(t, ctx, db, tc.table, poolID, 0, "void")
			assertCatalogStatus(t, ctx, db, poolID, 4, "void")

			assertHistoryActions(t, ctx, cli, poolID, map[string]bool{
				"CREATE": true, "APPLY": true, "OFFLINE": true, "VOID": true,
			})
			assertHistoryOperator(t, ctx, cli, poolID, 424242)

			if _, err := cli.DeleteAdminPlayPools(ctx, &play.DeleteAdminPlayPoolsReq{PoolIds: []int64{poolID}}); err != nil {
				t.Fatalf("delete: %v", err)
			}
			cleaned = true
			assertRowGone(t, ctx, db, tc.table, poolID)
			assertHistoryActions(t, ctx, cli, poolID, map[string]bool{"DELETE": true})
			assertHistoryOperator(t, ctx, cli, poolID, 424242)
		})
	}
}

func createPool(t *testing.T, ctx context.Context, cli play.PlayClient, tc lifecycleMode) int64 {
	t.Helper()
	resp, err := cli.CreatePlayPool(ctx, &play.CreatePlayPoolReq{
		IdempotencyKey: fmt.Sprintf("play-it-%s-%d", tc.mode, time.Now().UnixNano()),
		Mode:           tc.mode,
		Name:           "play integration " + tc.mode,
		PriceFen:       100,
		ConfigJson:     tc.config,
		Prizes:         tc.prizes,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return resp.PoolId
}

func assertRuntimeStatus(t *testing.T, ctx context.Context, db *sql.DB, table string, poolID int64, want int64, phase string) {
	t.Helper()
	var got int64
	if err := db.QueryRowContext(ctx, "SELECT status FROM "+table+" WHERE id = ?", poolID).Scan(&got); err != nil {
		t.Fatalf("%s: query %s status: %v", phase, table, err)
	}
	if got != want {
		t.Fatalf("%s: runtime status=%d want %d", phase, got, want)
	}
}

func assertCatalogStatus(t *testing.T, ctx context.Context, db *sql.DB, poolID int64, want int64, phase string) {
	t.Helper()
	var got int64
	if err := db.QueryRowContext(ctx, "SELECT status FROM play_pool_catalog WHERE id = ?", poolID).Scan(&got); err != nil {
		t.Fatalf("%s: query catalog status: %v", phase, err)
	}
	if got != want {
		t.Fatalf("%s: catalog status=%d want %d", phase, got, want)
	}
}

func assertInList(t *testing.T, ctx context.Context, cli play.PlayClient, poolID int64, want bool, phase string) {
	t.Helper()
	resp, err := cli.ListPlayPools(ctx, &play.ListPlayPoolsReq{PageSize: 200})
	if err != nil {
		t.Fatalf("%s: list: %v", phase, err)
	}
	found := false
	for _, item := range resp.Items {
		if item.PoolId == poolID {
			found = true
			break
		}
	}
	if found != want {
		t.Fatalf("%s: list contains=%v want %v", phase, found, want)
	}
}

func assertRowGone(t *testing.T, ctx context.Context, db *sql.DB, table string, poolID int64) {
	t.Helper()
	var n int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE id = ?", poolID).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	if n != 0 {
		t.Fatalf("%s still has %d row(s)", table, n)
	}
}

func assertHistoryActions(t *testing.T, ctx context.Context, cli play.PlayClient, poolID int64, want map[string]bool) {
	t.Helper()
	resp, err := cli.ListPlayPoolHistory(ctx, &play.ListPlayPoolHistoryReq{PoolId: poolID, Limit: 50})
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	got := map[string]bool{}
	for _, item := range resp.Items {
		got[item.Action] = true
	}
	for action := range want {
		if !got[action] {
			t.Fatalf("history missing action %s, got %v", action, got)
		}
	}
}

func assertHistoryOperator(t *testing.T, ctx context.Context, cli play.PlayClient, poolID int64, want int64) {
	t.Helper()
	resp, err := cli.ListPlayPoolHistory(ctx, &play.ListPlayPoolHistoryReq{PoolId: poolID, Limit: 50})
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	for _, item := range resp.Items {
		if item.OperatorId != want {
			t.Fatalf("history %s operator=%d want %d", item.Action, item.OperatorId, want)
		}
	}
}

func assertGashaponDetail(t *testing.T, ctx context.Context, cli play.PlayClient, poolID int64) {
	t.Helper()
	resp, err := cli.GetGashapon(ctx, &play.GetGashaponReq{ConfigId: poolID})
	if err != nil {
		t.Fatalf("get gashapon: %v", err)
	}
	if len(resp.Prizes) != 1 || resp.Prizes[0].PrizeGrade != "C" || resp.Prizes[0].Name != "C赏" {
		t.Fatalf("gashapon regular prizes = %+v", resp.Prizes)
	}
	var lucky *play.GashaponSpecialPrizeItem
	for _, p := range resp.SpecialPrizes {
		if p.SpecialKind == "LUCKY" {
			lucky = p
		}
	}
	if lucky == nil {
		t.Fatal("gashapon LUCKY prize missing")
	}
	if lucky.Name != "阶段Lucky" || lucky.PrizeGrade != "Lucky" {
		t.Fatalf("lucky name/grade = %q/%q", lucky.Name, lucky.PrizeGrade)
	}
	if lucky.StageStart != 1 || lucky.StageEnd != 10 {
		t.Fatalf("lucky stage range = %d..%d want 1..10", lucky.StageStart, lucky.StageEnd)
	}
}
