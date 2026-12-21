package script

// ReceiveRedPacket 原子地弹出一个金额并记录领取者。
const ReceiveRedPacket = `
local poolKey   = KEYS[1]
local recordKey = KEYS[2]
local userId    = ARGV[1]

if redis.call('HEXISTS', recordKey, userId) == 1 then
	return {-1}
end

local amount = redis.call('LPOP', poolKey)
if not amount then
	return {-2}
end

redis.call('HSET', recordKey, userId, amount)

local left = redis.call('LLEN', poolKey)
local completed = 0
if left == 0 then
	completed = 1
end

return {tonumber(amount), completed}
`

// ScanExpired 从过期 zset 中弹出已到期的红包 ID。
const ScanExpired = `
local zsetKey  = KEYS[1]
local nowArg   = ARGV[1]
local maxCount = tonumber(ARGV[2])

if not maxCount or maxCount <= 0 then 
	maxCount = 500
end

local nowMs
if not nowArg or nowArg == '' or tonumber(nowArg) <= 0 then
	local t = redis.call('TIME')
	nowMs = (tonumber(t[1]) * 1000) + math.floor(tonumber(t[2]) / 1000)
else 
	nowMs = tonumber(nowArg)
end

local expired = redis.call('ZRANGEBYSCORE', zsetKey, '-inf', nowMs, 'LIMIT', 0, maxCount)
if #expired == 0 then
    return {}
end

for i = 1, #expired do
	redis.call('ZREM', zsetKey, expired[i])
end

return expired
`

// RemainAmount 汇总红包池中剩余的金额。
const RemainAmount = `
local lkey = KEYS[1]
local items = redis.call('LRANGE', lkey, 0, -1)
local total = 0
for i = 1, #items do
	total = total + tonumber(items[i])
end
return total
`
