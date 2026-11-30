# 玩法框架（play-rpc + gateway 购买流）

> 2026-11 接口化：36 个 typed SAGA 分支 RPC + 5 个 List 收敛为 **7 个通用 RPC**；
> 读/玩法/管理接口保留 20 个，共 **27 个 RPC**。goctl 可安全重生成。

## 1. 分层

```
pkg/proto/play.proto
├── enum PlayMode                 # 6 种玩法
├── PlayLock/Release/Settle/SettleRevert/Grant/GrantRevert
├── PlayListRecords
└── 20 个读/玩法/管理 RPC（Get*/List*/记忆翻牌玩法/Assign/CheckPrizesGranted）

app/play/
├── internal/logic/               # goctl 生成：27 个桩 + playDispatch.go
│   ├── playLockLogic.go          #   通用分支桩 → doPlayLock
│   ├── ...
│   └── getGashaponLogic.go       #   读接口桩 → gameimpl.NewGetGashaponLogic
├── internal/gameimpl/            # 手写实现（按 SAGA 阶段拆文件）
│   ├── gashapon_{lock,release,settle,grant,query,ops}.go
│   ├── fullcar_{lock,release,settle,grant,query,ops}.go
│   ├── combochain_{...}.go
│   ├── dig_{...}.go
│   ├── groupbuy_{...}.go
│   ├── memorymatch_{lock,settle,grant,session,round,champion,ops}.go
│   └── shared.go
└── internal/playkit/             # BarrierTx / LoadQuote / LockQuote / GrantAll
```

`logic` 只做转发，`gameimpl` 是唯一实现层。goctl 重生成只会覆盖 `logic` 桩和 pb/client/server，不会碰 `gameimpl`。

## 2. 7 个通用 SAGA 分支

| RPC | payload 内容 | 补偿 |
|---|---|---|
| `PlayLock` | typed `LockXxxReq` | `PlayRelease`（**复用 PlayLockReq**，DTM 透传正向 payload） |
| `PlaySettle` | typed `SettleXxxReq` | `PlaySettleRevert`（同一 `PlaySettleReq`） |
| `PlayGrant` | typed `GrantXxxReq` | `PlayGrantRevert`（同一 `PlayGrantReq`） |
| `PlayListRecords` | mode + requestId/userId/page | — |

固定顺序：`lock → authorize → settle → grant → capture`。  
补偿由 DTM 反向执行：`captureRevert → grantRevert → settleRevert → cancel → release`。

## 3. 网关购买流

```
app/gateway/internal/saga/
├── mode.go        # PurchaseMode[Req] + RunBuy
├── branches.go    # PlayBranches：固定 5 分支 + 通用 Play* 路径
└── wallet.go      # 02 冻结 / 05 捕获

app/gateway/internal/playapi/
└── playapi.go     # PlayListRecords 封装（payload → typed 响应）
```

每个玩法实现一个 `purchaseMode`：

```go
type purchaseMode struct{ log logx.Logger }

func (m purchaseMode) BuildBranches(...) ([]saga.Branch, error) {
    lockBytes, _ := proto.Marshal(&playClient.LockGashaponReq{...})
    return saga.PlayBranches(..., saga.PlayBranchSet{
        LockPath:    c.PlayRpcDirect + saga.PathPlayLock,
        ReleasePath: c.PlayRpcDirect + saga.PathPlayRelease,
        LockPayload: &play.PlayLockReq{Mode: ..., Payload: lockBytes, ...},
        ...
    }), nil
}
```

## 4. 新增玩法的标准步骤

1. `play.proto`：`PlayMode` 加枚举值；通用分支不需要加 RPC。
2. `gameimpl`：新增 `<mode>_lock.go / _settle.go / _grant.go / _query.go / _ops.go`。
3. `logic/playDispatch.go`：在 `doPlayLock/Release/Settle/Grant/ListRecords` 加 case，反序列化 payload → 调 `gameimpl`。
4. 网关：新增 `<mode>/purchaseMode.go`，实现 `saga.PurchaseMode`。
5. 读/玩法接口：按需在 `play.proto` 加 typed RPC（读接口仍保留类型安全）。
6. 测试：core 单测 + `saga.PlayBranches` 顺序测试 + 场景冒烟。

## 5. goctl 约束

- `bash script/goctl.sh play` 会重新生成 `logic` 27 个桩 + pb/client/server；
- **不要再把实现写回 `logic`**，否则重生成会冲突；
- 实现只写 `gameimpl`，桩只做转发；
- 通用分支桩改的是 `playDispatch.go`（手写文件，goctl 不会覆盖）。

## 6. 验证

```bash
go build ./...
go test ./...
go vet ./app/play/... ./app/gateway/...
```

部署冒烟：扭蛋 / 满车 / 连击链 / 挖宝 / 拼团 / 记忆翻牌各买一次；
并验证一次失败补偿（`PlaySettleRevert` + `PlayRelease`）。

## 7. 玩法池模型（按玩法拆表）

公共索引只保留很薄的一层，配置和奖池全部按玩法分表：

| 表 | 用途 |
| --- | --- |
| `play_pool_catalog` | 公共索引（mode/name/status/price/ip/tags/weight/admin_json/void 信息，ID 从 1000000 起） |
| `play_pool_history` | 修改历史（CREATE / UPDATE / APPLY / OFFLINE / DELETE / VOID），不参与开奖 |
| `play_pool_requests` | 创建/修改幂等（idempotency_key + request_hash） |
| `play_<mode>_pools` | 该玩法的当前配置（pool_id/price_fen/config_json） |
| `play_<mode>_prizes` | 该玩法的当前奖池（统一字段，玩法只解释自己关心的列） |

状态只有 `DRAFT(1) / LIVE(2) / OFFLINE(3) / VOID(4)`，没有版本：

```text
DRAFT   可编辑、可发布
LIVE    运行中；不可编辑、不可删除
OFFLINE 已下架；可编辑、可重新发布、可删除
VOID    已作废；立即停止展示和运行，可删除
```

线上出问题时的标准动作：下架或作废旧池，新建新池，不复用旧 ID。
删除只允许 DRAFT/OFFLINE/VOID，并清理对应运行表；历史保留 `DELETE`。

RPC（`play.proto`）：`CreatePlayPool / PublishPlayPool / RetirePlayPool / VoidPlayPool / GetPlayPool / ListPlayPools / ListPlayPoolHistory`。
后台路由：`/gacha/play-pools*`，权限 `gacha.pool:{read,create,publish}`，
对应 `pkg/adminop/operations.go` 的 `console.playpool.*`。后台列表行内可查看修改历史。

### 7.1 config_json 约定（camelCase）

| mode | config_json |
| --- | --- |
| gashapon | `{}`（特别赏在 prizes 里） |
| fullcar | `{"seatCount":4}` |
| combochain | `{"ticketsPerCar":2,"totalCars":10,"tierTriggerProbabilityBps":300}` |
| dig | `{"cellCount":9}` |
| groupbuy | `{"targetBetCount":3,"perBetAwardLimit":0}` |
| memorymatch | `{"roundsPerPurchase":3,"maxPairCount":3,...,"facePresets":[...],"backPresets":[...]}` |

### 7.2 special_kind / target_value

| mode | special_kind | target_value |
| --- | --- | --- |
| gashapon | 空=普通赏；LAST / MVP / LUCKY | LUCKY 的档位 |
| fullcar | 空=普通条目；SETTLEMENT=整车结算奖 | 结算 tier（1 幸运 / 2 普通） |
| combochain | GLOBAL / COMBO_TIER / EMPTY_STREAK / WIN_STREAK | GLOBAL 的槽位 |
| dig | 空 | 格子编号 0..cellCount-1 |
| groupbuy | 空=普通条目；LUCKY；LUCKY_CHILD | LUCKY_CHILD 指向的幸运奖 prizeIndex |
| memorymatch | 空 | 碰数（0=谢谢参与） |

拼团普通子奖用 `has_parent=true + parent_index=父奖 prizeIndex`；
连击链共享奖的 `tierWeight/concentrateThreshold/streakThreshold` 放 `extra_json`。

### 7.3 投影

`PublishPlayPool` 在同一事务内调用玩法包 `modes/<mode>.Materialize` 写运行表：
gashapon→`gashapon_configs/entries/state`、fullcar→`full_car_*`、
combochain→`combo_chain_configs`、dig→`dig_box_configs/cells`、
groupbuy→`group_buy_configs/entries`、memorymatch→`memory_match_configs/entries`。
重复发布幂等；重新发布会重置对应玩法的运行态（`*_state` /
`gashapon_lucky_assignments`），历史 `*_records` 保留，管理端应在无进行中购买时发布。

实物 SKU：各玩法 `prizes` 行使用 `prize_type=2 + sku_id`。
当前 **6 个玩法** 均已支持实物 SKU（普通条目/奖档/格子/全局槽/拼团幸运奖与子奖）：
发布投影到运行表 `prize_kind=5 + sku_id`，发奖时 `playkit.KindGoods` 调
`money.GrantPlayAsset`，按 `asset_no="pa_"+grantNo` 幂等写入 `gacha_money.assets`
（`source=play`、`pool_id`、`sku_id`、`state=1 AVAILABLE`）。
扭蛋特别赏（LAST/MVP/LUCKY）与整车结算奖仍只支持现金/积分/券。
发布前会按 catalog `GetSKU` 校验实物奖存在、ACTIVE、PHYSICAL。

### 7.4 生命周期集成测试

`app/play/internal/gameimpl/lifecycle_integration_test.go` 使用 `integration` build tag，
覆盖六种玩法的 创建 → 发布 → 下架 → 重新发布 → 作废 → 删除，
并校验运行表 status、公开列表、catalog 状态和历史记录。

```bash
PLAY_IT_RPC=play-rpc:9316 \
PLAY_IT_DSN='root:we7root@tcp(mysql:3306)/gacha_play?charset=utf8mb4&parseTime=True&loc=Local' \
go test -tags=integration ./app/play/internal/gameimpl -run TestPlayPoolLifecycle -v
```

未设置环境变量时测试自动跳过，不会影响普通 `go test ./...`。
测试会创建并删除测试池；如果失败，defer 会尝试作废并删除。

### 7.5 吉祥赏详情

`GetGashapon` 除余票/总票/参与人数外，还返回：

```text
prizes[]                 普通赏概览（赏别、名称、数量、权重、图片、奖品）
specialPrizes[]          特别赏（名称、赏别、图片、进度）
specialPrizes[].stageStart/stageEnd  阶段 LUCKY 的票据区间
```

阶段 LUCKY 的区间与 `core.StagedGashaponAwards` 一致：
按 LUCKY 阶段顺序把总票数均分，例如 5000 抽 / 5 个阶段 → 1-1000、1001-2000……
后台新增 LUCKY 赏时会自动分配下一个阶段顺序。


