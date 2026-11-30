import { get, post } from './api'
import type {
  GashaponBuyResponse,
  GashaponDetailResponse,
  GashaponRecordsResponse,
  ListPlayPoolsResponse,
  PlayPoolSummary,
} from './types'

// 扭蛋服务（M12c）：端点 /gashapon（与后端 routes.go 一致）

/** 已上线玩法池列表（用于解析真实吉祥赏 configId） */
export function listPlayPools(mode = 'gashapon'): Promise<PlayPoolSummary[]> {
  return get<ListPlayPoolsResponse>('/play-pools', { mode, pageSize: 100 }).then((r) => r.items ?? [])
}

/** 首页/默认入口使用：优先第一个已上线吉祥赏池，没有则回退种子 1 号机。 */
export async function getDefaultGashapon(): Promise<GashaponDetailResponse | null> {
  try {
    const pools = await listPlayPools('gashapon')
    if (pools.length > 0) return await getGashapon(pools[pools.length - 1].poolId)
  } catch {
    // 列表失败时回退种子
  }
  try {
    return await getGashapon(1)
  } catch {
    return null
  }
}

/** 扭蛋详情（特别奖进度/余票/参与人数/单价） */
export function getGashapon(configId: number): Promise<GashaponDetailResponse> {
  return get<GashaponDetailResponse>(`/gashapon/${configId}`)
}

/** 扭蛋抽取（SAGA 提交，异步开奖）：count 本次抽数；同幂等键重试复用同一事务 */
export function gashaponBuy(
  configId: number,
  count: number,
  idempotencyKey: string,
): Promise<GashaponBuyResponse> {
  return post<GashaponBuyResponse>(
    `/gashapon/${configId}/buy`,
    { count },
    { headers: { 'Idempotency-Key': idempotencyKey } },
  )
}

/** 扭蛋记录：requestId 精确查询或分页列表 */
export function listGashaponRecords(params?: {
  requestId?: string
  page?: number
  pageSize?: number
}): Promise<GashaponRecordsResponse> {
  return get<GashaponRecordsResponse>('/gashapon/records', params)
}
