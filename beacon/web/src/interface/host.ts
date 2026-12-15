/**
 * @Author     : Amu
 * @Date       : 2024/3/7 14:48
 * @Description:
 */

export interface InstallTokenResult {
    token: string
    ca_fingerprint?: string
    /** 短时令牌的过期时间（Unix 秒）；静态令牌兼容模式下省略 */
    expires_at?: number
}

export interface HostInfo {
    timestamp: number
    stale?: boolean
    uptime: string
    hostname: string
    os: string
    platform: string
    platform_version: string
    kernel_version: string
    kernel_arch: string
    freshness: Freshness
}

export interface Freshness {
    collected_at: number
    age_seconds: number
    stale: boolean
    degraded: boolean
}

export interface Usage {
    timestamp: number
    value: number
}

export interface DiskIO {
    timestamp: number
    io_read: number
    io_write: number
}

export interface DiskUsage {
    device: string
    data: DiskIO[]
    /** 容量占用百分比序列（0–100），与 CPU/内存趋势的 Usage 同构 */
    space: Usage[]
}

export interface DiskUsageResult {
    usage: DiskUsage[]
}

export interface NetIO {
    timestamp: number
    bytes_sent: number
    bytes_recv: number
}

export interface NetUsage {
    ethernet: string
    data: NetIO[]
}

export interface NetUsageResult {
    usage: NetUsage[]
}

/** 某一时刻的 TCP 连接数快照（按状态分类） */
export interface NetConnPoint {
    timestamp: number
    total: number
    established: number
    time_wait: number
    listen: number
    close_wait: number
}

export interface NetConnUsageResult {
    points: NetConnPoint[]
    /** 最新采样，不受查询窗口限制；旧版 Agent 未上报时为空 */
    latest?: NetConnPoint | null
    freshness?: Freshness
}

export interface CPUInfo {
    timestamp: number
    stale?: boolean
    percent: number
    cores: number
    freshness: Freshness
}

export interface MemInfo {
    timestamp: number
    stale?: boolean
    percent: number
    total: number
    used: number
    freshness: Freshness
}
export interface DiskInfo {
    timestamp: number
    stale?: boolean
    device: string
    percent: number
    total: number
    used: number
}
export interface DiskInfoResult {
    info: DiskInfo[]
    freshness: Freshness
}

export interface CPUTrendingArgs {
    start_time: number
    end_time: number
}

export interface CPUTrending {
    data: Usage[]
}

export interface MemTrendingArgs {
    start_time: number
    end_time: number
}

export interface MemTrending {
    data: Usage[]
}

export interface DiskTrendingArgs {
    start_time: number
    end_time: number
}

export interface NetTrendingArgs {
    start_time: number
    end_time: number
}
