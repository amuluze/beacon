/**
 * Backend-returned Chinese labels (route resource names, seeded roles, default
 * alarm title and system audit messages) mapped for the English console.
 * Chinese UI keeps the raw backend values so stored data stays untouched.
 */
const EN_LABELS: Record<string, string> = {
    'AI 会话': 'AI Session',
    'AI 发送': 'AI send',
    'AI 审批': 'AI approval',
    'AI 取消': 'AI cancel',
    'AI 定时任务触发': 'AI scheduled task triggered',
    'AI 定时任务跳过': 'AI scheduled task skipped',
    'Agent 上报监控数据': 'Report Agent metrics',
    '下载 Collia 安装包': 'Download Collia package',
    '下载 Collia 控制 CA': 'Download Collia control CA',
    '下载 Collia 证书': 'Download Collia certificate',
    '下载 Collia 配置': 'Download Collia config',
    '停止容器': 'Stop container',
    '创建 AI Provider': 'Create AI Provider',
    '创建 AI 会话': 'Create AI conversation',
    '创建 AI 定时任务': 'Create AI scheduled task',
    '创建容器': 'Create container',
    '创建文件': 'Create file',
    '创建文件夹': 'Create folder',
    '创建用户': 'Create user',
    '创建网络': 'Create network',
    '创建角色': 'Create role',
    '创建邮件告警配置': 'Create mail alert settings',
    '删除 AI Provider': 'Delete AI Provider',
    '删除 AI 会话': 'Delete AI conversation',
    '删除 AI 定时任务': 'Delete AI scheduled task',
    '删除容器': 'Remove container',
    '删除文件': 'Delete file',
    '删除用户': 'Delete user',
    '删除网络': 'Delete network',
    '删除角色': 'Delete role',
    '删除钉钉告警配置': 'Delete DingTalk alert settings',
    '删除镜像': 'Remove image',
    '升级 Collia': 'Upgrade Collia',
    '启动容器': 'Start container',
    '导入镜像': 'Import image',
    '导出审计日志': 'Export audit log',
    '已有查询接口': 'Existing query API',
    '手动触发 AI 定时任务': 'Trigger AI scheduled task manually',
    '拉取镜像': 'Pull image',
    '文件下载': 'Download file',
    '文件搜索': 'Search files',
    '更新 AI Provider': 'Update AI Provider',
    '更新 AI 会话': 'Update AI conversation',
    '更新 AI 定时任务': 'Update AI scheduled task',
    '更新 Agent 自动更新设置': 'Update Agent auto-update setting',
    '更新 Docker 镜像设置': 'Update Docker registry mirror settings',
    '更新 token': 'Refresh token',
    '更新企业微信告警配置': 'Update WeCom alert settings',
    '更新告警消息标题': 'Update alert message title',
    '更新告警阈值': 'Update alarm thresholds',
    '更新密码': 'Update password',
    '更新用户': 'Update user',
    '更新角色': 'Update role',
    '更新资源状态': 'Update resource status',
    '更新邮件告警配置': 'Update mail alert settings',
    '更新钉钉告警配置': 'Update DingTalk alert settings',
    '更新飞书告警配置': 'Update Feishu alert settings',
    '查询 AI Provider': 'Query AI Providers',
    '查询 AI 任务运行记录': 'Query AI task runs',
    '查询 AI 会话': 'Query AI conversations',
    '查询 AI 定时任务': 'Query AI scheduled tasks',
    '查询 AI 消息': 'Query AI messages',
    '查询 Agent 列表': 'Query Agent list',
    '查询 Agent 自动更新设置': 'Query Agent auto-update setting',
    '查询 Beacon 版本与更新状态': 'Query Beacon version and update status',
    '查询主机信息': 'Query host info',
    '查询企业微信告警配置': 'Query WeCom alert settings',
    '查询告警消息标题': 'Query alert message title',
    '查询告警阈值': 'Query alarm thresholds',
    '查询权限': 'Query session permissions',
    '查询用户': 'Query users',
    '查询角色': 'Query roles',
    '查询许可证状态': 'Query license status',
    '查询资源': 'Query resources',
    '查询邮件告警配置': 'Query mail alert settings',
    '查询钉钉告警配置': 'Query DingTalk alert settings',
    '查询飞书告警配置': 'Query Feishu alert settings',
    '模型凭证代理': 'Model credential proxy',
    '测试': 'Test',
    '测试 AI Provider': 'Test AI Provider',
    '测试企业微信告警': 'Test WeCom alert',
    '测试邮件告警': 'Test mail alert',
    '测试钉钉告警': 'Test DingTalk alert',
    '测试飞书告警': 'Test Feishu alert',
    '清理虚悬镜像': 'Prune dangling images',
    '激活许可证': 'Activate license',
    '登出': 'Logout',
    '登录': 'Login',
    '终端会话': 'Terminal session',
    '编辑容器': 'Edit container',
    '获取 CPU 使用率': 'Get CPU usage',
    '获取 CPU 信息': 'Get CPU info',
    '获取 CSRF Cookie': 'Get CSRF cookie',
    '获取 Collia 安装令牌': 'Get Collia install token',
    '获取 Collia 安装脚本': 'Get Collia install script',
    '获取 Docker 版本信息': 'Get Docker version',
    '获取 Docker 镜像设置': 'Get Docker registry mirror settings',
    '获取主机信息': 'Get host info',
    '获取内存使用率': 'Get memory usage',
    '获取内存信息': 'Get memory info',
    '获取审计日志': 'Query audit logs',
    '获取容器列表': 'List containers',
    '获取容器工作区概览': 'Get container workspace summary',
    '获取容器资源使用情况': 'Get container resource usage',
    '获取磁盘使用率': 'Get disk usage',
    '获取磁盘信息': 'Get disk info',
    '获取网络使用率': 'Get network usage',
    '获取网络列表': 'List networks',
    '获取网络连接数': 'Get network connections',
    '获取镜像列表': 'List images',
    '解绑许可证': 'Deactivate license',
    '读取容器日志': 'Read container logs',
    '跨主机概览': 'Cross-host overview',
    '重启容器': 'Restart container',
    '管理员': 'Admin',
    '普通用户': 'Standard User',
    'Beacon 主机告警': 'Beacon Host Alert',
    '新会话': 'New conversation',
    '已配置': 'Configured',
    '激活许可证失败': 'License activation failed',
    '解绑许可证失败': 'License deactivation failed',
    '资源管理接口不可禁用': 'Resource management APIs cannot be disabled',
    '告警消息标题不能为空': 'Alert message title cannot be empty',
    '告警消息标题不能包含换行': 'Alert message title cannot contain line breaks',
    '告警消息标题不能超过 128 个字符': 'Alert message title cannot exceed 128 characters',
    '启用钉钉告警前必须配置 Webhook': 'Configure a Webhook before enabling DingTalk alerts',
    '请先配置钉钉 Webhook': 'Configure DingTalk Webhook first',
    '钉钉 Webhook 格式无效': 'Invalid DingTalk Webhook format',
    '钉钉 Webhook 必须使用官方 HTTPS 地址': 'DingTalk Webhook must use the official HTTPS URL',
    '钉钉 Webhook 地址包含不允许的内容': 'DingTalk Webhook URL contains disallowed content',
    '钉钉 Webhook 路径无效': 'Invalid DingTalk Webhook path',
    '钉钉 Webhook 查询参数无效': 'Invalid DingTalk Webhook query parameters',
    '钉钉 Webhook 缺少 access_token': 'DingTalk Webhook is missing access_token',
    '创建钉钉告警请求失败': 'Failed to create DingTalk alert request',
    '发送钉钉告警失败或超时': 'Failed to send DingTalk alert or timed out',
    '钉钉 Webhook 返回了无效响应': 'DingTalk Webhook returned an invalid response',
    '启用飞书告警前必须配置 Webhook': 'Configure a Webhook before enabling Feishu alerts',
    '请先配置飞书 Webhook': 'Configure Feishu Webhook first',
    '飞书 Webhook 格式无效': 'Invalid Feishu Webhook format',
    '飞书 Webhook 必须使用官方 HTTPS 地址': 'Feishu Webhook must use the official HTTPS URL',
    '飞书 Webhook 地址包含不允许的内容': 'Feishu Webhook URL contains disallowed content',
    '飞书 Webhook 路径无效': 'Invalid Feishu Webhook path',
    '飞书 Webhook 缺少有效的 hook 标识': 'Feishu Webhook is missing a valid hook ID',
    '飞书 Webhook 不允许携带查询参数': 'Feishu Webhook must not include query parameters',
    '创建飞书告警请求失败': 'Failed to create Feishu alert request',
    '发送飞书告警失败或超时': 'Failed to send Feishu alert or timed out',
    '飞书 Webhook 返回了无效响应': 'Feishu Webhook returned an invalid response',
    '启用企业微信告警前必须配置 Webhook': 'Configure a Webhook before enabling WeCom alerts',
    '请先配置企业微信 Webhook': 'Configure WeCom Webhook first',
    '企业微信 Webhook 格式无效': 'Invalid WeCom Webhook format',
    '企业微信 Webhook 必须使用官方 HTTPS 地址': 'WeCom Webhook must use the official HTTPS URL',
    '企业微信 Webhook 地址包含不允许的内容': 'WeCom Webhook URL contains disallowed content',
    '企业微信 Webhook 路径无效': 'Invalid WeCom Webhook path',
    '企业微信 Webhook 查询参数无效': 'Invalid WeCom Webhook query parameters',
    '企业微信 Webhook 缺少 key': 'WeCom Webhook is missing key',
    '创建企业微信告警请求失败': 'Failed to create WeCom alert request',
    '发送企业微信告警失败或超时': 'Failed to send WeCom alert or timed out',
    '企业微信 Webhook 返回了无效响应': 'WeCom Webhook returned an invalid response',
}

const metricWords: Record<string, string> = {
    CPU: 'CPU',
    内存: 'memory',
    磁盘: 'disk',
}

function translateAlarmResource(resource: string): string {
    const match = resource.match(/^(\[[^\]]+\] .+?) (CPU|内存|磁盘(?: \S+)?)$/)
    if (!match)
        return resource
    const metric = match[2]
    if (metric.startsWith('磁盘'))
        return `${match[1]} disk${metric.slice(2)}`
    return `${match[1]} ${metricWords[metric] ?? metric}`
}

const DYNAMIC_PATTERNS: Array<(label: string) => string | undefined> = [
    (label) => {
        const match = label.match(/^(钉钉|飞书|企业微信) Webhook 返回 HTTP (\d+)$/)
        if (!match)
            return
        const channel = match[1] === '企业微信' ? 'WeCom' : match[1] === '飞书' ? 'Feishu' : 'DingTalk'
        return `${channel} Webhook returned HTTP ${match[2]}`
    },
    (label) => {
        const match = label.match(/^(钉钉|飞书|企业微信) Webhook 拒绝请求（(?:errcode|code)=(-?\d+)）$/)
        if (!match)
            return
        const channel = match[1] === '企业微信' ? 'WeCom' : match[1] === '飞书' ? 'Feishu' : 'DingTalk'
        return `${channel} Webhook rejected the request (code=${match[2]})`
    },
    (label) => {
        const match = label.match(/^编码(钉钉|飞书|企业微信)告警消息失败: (.*)$/)
        if (!match)
            return
        const channel = match[1] === '企业微信' ? 'WeCom' : match[1] === '飞书' ? 'Feishu' : 'DingTalk'
        return `Failed to encode ${channel} alert message: ${match[2]}`
    },
    (label) => {
        const match = label.match(/^(\[[^\]]+\] .+?) (CPU|内存|磁盘(?: \S+)?) 使用率连续 (\d+) 分钟超过 (\d+)%$/)
        if (!match)
            return
        return `${translateAlarmResource(`${match[1]} ${match[2]}`)} usage exceeded ${match[4]}% for ${match[3]} minutes`
    },
    (label) => {
        const match = label.match(/^(\[[^\]]+\] .+?) (CPU|内存|磁盘(?: \S+)?) 使用率超过 (\d+)%$/)
        if (!match)
            return
        return `${translateAlarmResource(`${match[1]} ${match[2]}`)} usage exceeded ${match[3]}%`
    },
    (label) => {
        const match = label.match(/^(\[[^\]]+\] .+?) (CPU|内存|磁盘(?: \S+)?) 使用率已恢复至 (\d+)% 以下$/)
        if (!match)
            return
        return `${translateAlarmResource(`${match[1]} ${match[2]}`)} usage recovered below ${match[3]}%`
    },
    (label) => {
        const match = label.match(/^(\[[^\]]+\]) 容器 (.+) 的状态由 (.+) 变为 (.+)$/)
        if (!match)
            return
        return `${match[1]} Container ${match[2]} state changed from ${match[3]} to ${match[4]}`
    },
    (label) => {
        const match = label.match(/^(.+) 手动运行$/)
        if (!match)
            return
        return `${match[1]} manual run`
    },
]

export function localizeBackendLabel(label: string, locale: string): string {
    if (!label || locale !== 'en')
        return label
    const direct = EN_LABELS[label]
    if (direct)
        return direct
    for (const pattern of DYNAMIC_PATTERNS) {
        const translated = pattern(label)
        if (translated)
            return translated
    }
    return label
}
