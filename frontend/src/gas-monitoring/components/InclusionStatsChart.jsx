import { useMemo } from "react";
import {
    Bar,
    BarChart,
    CartesianGrid,
    Legend,
    ResponsiveContainer,
    Tooltip,
    XAxis,
    YAxis
} from "recharts";
import "../css/InclusionStatsChart.css";

const WAIT_BLOCK_COLORS = ["#38bdf8", "#818cf8", "#c084fc", "#f59e0b", "#f87171", "#34d399"];

const firstDefined = (...values) => values.find(value => value !== undefined && value !== null);

const toNumber = value => {
    const number = Number(value);
    return Number.isFinite(number) ? number : 0;
};

const keyForWaitBlock = waitBlock => `waitBlock_${String(waitBlock).replace(".", "_")}`;

const formatRange = (item, fallback) => {
    const label = firstDefined(item.gas_range, item.gasRange, item.range, item.label, item.name);
    if (label !== undefined) return String(label);

    const lower = firstDefined(
        item.min_gwei,
        item.minGwei,
        item.min_priority,
        item.minPriority,
        item.lower_bound,
        item.lowerBound,
        item.from
    );
    const upper = firstDefined(
        item.max_gwei,
        item.maxGwei,
        item.max_priority,
        item.maxPriority,
        item.upper_bound,
        item.upperBound,
        item.to
    );
    if (lower !== undefined && upper !== undefined) return `${lower}–${upper} Gwei`;

    const bucket = firstDefined(item.bucket, item.Bucket);
    return bucket !== undefined ? `Bucket ${bucket}` : `Range ${fallback + 1}`;
};

const normaliseWaitBlockCounts = stat => {
    const rawCounts = firstDefined(stat.wait_block_count, stat.waitBlockCount, stat.wait_blocks, stat.waitBlocks);
    if (!rawCounts) return [];

    const entries = Array.isArray(rawCounts)
        ? rawCounts.map((item, index) => [index, item])
        : Object.entries(rawCounts);

    return entries.map(([key, item]) => ({
        waitBlock: toNumber(firstDefined(item?.wait_block, item?.waitBlock, key)),
        txCount: toNumber(firstDefined(item?.tx_count, item?.txCount, item?.count, item?.transaction_count))
    }));
};

const normaliseStats = (gasData, feeStatistics) => {
    const rawBuckets = firstDefined(
        feeStatistics?.buckets,
        feeStatistics?.Buckets,
        feeStatistics?.data?.buckets,
        feeStatistics?.data?.Buckets
    );
    const rawStats = firstDefined(
        rawBuckets,
        gasData?.inclusion_stats,
        gasData?.inclusionStats,
        gasData?.fee_bucket_stats,
        gasData?.feeBucketStats,
        gasData?.tx_inclusion_stats,
        gasData?.txInclusionStats
    );

    if (!rawStats) return [];

    const entries = Array.isArray(rawStats)
        ? rawStats.map((item, index) => [index, item])
        : Object.entries(rawStats);

    return entries.map(([key, item], index) => {
        const stat = item ?? {};
        const declaredTransactionCount = firstDefined(
            stat.total_tx_count,
            stat.totalTxCount,
            stat.tx_count,
            stat.txCount,
            stat.count,
            stat.transaction_count
        );
        const totalWaitBlocks = toNumber(firstDefined(stat.total_wait_blocks, stat.totalWaitBlocks));
        const totalWaitSeconds = toNumber(firstDefined(stat.total_wait_seconds, stat.totalWaitSeconds));
        const averageBlocks = firstDefined(
            stat.avr_wait_blocks,
            stat.avrWaitBlocks,
            stat.avg_wait_blocks,
            stat.avgWaitBlocks,
            stat.average_wait_blocks,
            stat.averageWaitBlocks
        );
        const averageSeconds = firstDefined(
            stat.avr_wait_seconds,
            stat.avrWaitSeconds,
            stat.avg_wait_seconds,
            stat.avgWaitSeconds,
            stat.average_wait_seconds,
            stat.averageWaitSeconds,
            stat.avg_time_seconds,
            stat.avgTimeSeconds
        );
        const averageBlockValue = averageBlocks === undefined
            ? (toNumber(declaredTransactionCount) ? totalWaitBlocks / toNumber(declaredTransactionCount) : 0)
            : toNumber(averageBlocks);
        const averageSecondValue = averageSeconds === undefined
            ? (toNumber(declaredTransactionCount) ? totalWaitSeconds / toNumber(declaredTransactionCount) : 0)
            : toNumber(averageSeconds);
        const waitBlockCounts = normaliseWaitBlockCounts(stat);
        const distributionTransactionCount = waitBlockCounts.reduce((total, point) => total + point.txCount, 0);

        return {
            gasRange: formatRange({ ...stat, label: stat.label ?? (Array.isArray(rawStats) ? undefined : key) }, index),
            averageBlocks: averageBlockValue,
            averageSeconds: averageSecondValue,
            transactionCount: declaredTransactionCount === undefined
                ? distributionTransactionCount
                : toNumber(declaredTransactionCount),
            waitBlockCounts: waitBlockCounts.length
                ? waitBlockCounts
                : [{ waitBlock: Math.round(averageBlockValue), txCount: toNumber(declaredTransactionCount) }],
            minPriority: firstDefined(stat.min_priority, stat.minPriority, stat.min_gwei, stat.minGwei),
            maxPriority: firstDefined(stat.max_priority, stat.maxPriority, stat.max_gwei, stat.maxGwei),
        };
    });
};
const FEE_BUCKET_MERGE_THRESHOLD = 6;

const getLowerPriority = stat => {
    if (stat.minPriority !== undefined && stat.minPriority !== null) {
        return toNumber(stat.minPriority);
    }

    const match = String(stat.gasRange).match(/([\d.]+)\s*(?:[–-]|\+)/);
    return match ? Number(match[1]) : null;
};

const mergeHighFeeBuckets = stats => {
    const highFeeStats = stats.filter(stat => getLowerPriority(stat) >= FEE_BUCKET_MERGE_THRESHOLD);
    if (highFeeStats.length <= 1) return stats;

    const highFeeSet = new Set(highFeeStats);
    const waitBlockTotals = new Map();
    let transactionCount = 0;
    let weightedBlocks = 0;
    let weightedSeconds = 0;

    highFeeStats.forEach(stat => {
        transactionCount += stat.transactionCount;
        weightedBlocks += stat.averageBlocks * stat.transactionCount;
        weightedSeconds += stat.averageSeconds * stat.transactionCount;

        stat.waitBlockCounts.forEach(point => {
            waitBlockTotals.set(
                point.waitBlock,
                (waitBlockTotals.get(point.waitBlock) ?? 0) + point.txCount
            );
        });
    });

    const totalHighFeeTransactions = transactionCount || highFeeStats.length;
    const mergedStat = {
        gasRange: `${FEE_BUCKET_MERGE_THRESHOLD.toFixed(1)}+ Gwei`,
        averageBlocks: transactionCount ? weightedBlocks / transactionCount : highFeeStats.reduce((total, stat) => total + stat.averageBlocks, 0) / totalHighFeeTransactions,
        averageSeconds: transactionCount ? weightedSeconds / transactionCount : highFeeStats.reduce((total, stat) => total + stat.averageSeconds, 0) / totalHighFeeTransactions,
        transactionCount,
        waitBlockCounts: [...waitBlockTotals.entries()]
            .map(([waitBlock, txCount]) => ({ waitBlock, txCount }))
            .sort((left, right) => left.waitBlock - right.waitBlock),
        minPriority: FEE_BUCKET_MERGE_THRESHOLD,
        maxPriority: null
    };

    const merged = [];
    let inserted = false;
    stats.forEach(stat => {
        if (highFeeSet.has(stat)) {
            if (!inserted) {
                merged.push(mergedStat);
                inserted = true;
            }
            return;
        }
        merged.push(stat);
    });

    return merged;
};


const WaitBlockTooltip = ({ active, payload, label }) => {
    if (!active || !payload?.length) return null;

    const points = payload.filter(item => item.dataKey?.startsWith("waitBlock_"));
    return (
        <div className="inclusion-tooltip">
            <strong>{label}</strong>
            {points.map(point => (
                <span key={point.dataKey} style={{ color: point.color }}>
                    {point.name}: {toNumber(point.value).toLocaleString()} tx
                </span>
            ))}
        </div>
    );
};

export const InclusionStatsChart = ({ gasData, feeStatistics }) => {
    const stats = useMemo(
        () => mergeHighFeeBuckets(normaliseStats(gasData, feeStatistics)),
        [gasData, feeStatistics]
    );
    const { chartData, waitBlockValues } = useMemo(() => {
        const values = [...new Set(stats.flatMap(stat => stat.waitBlockCounts.map(point => point.waitBlock)))]
            .sort((left, right) => left - right);
        const data = stats.map(stat => ({
            ...stat,
            ...Object.fromEntries(
                stat.waitBlockCounts.map(point => [keyForWaitBlock(point.waitBlock), point.txCount])
            )
        }));

        return { chartData: data, waitBlockValues: values };
    }, [stats]);

    return (
        <section className="inclusion-chart-container">
            <div className="inclusion-chart-heading">
                <div>
                    <h2>Transaction Inclusion by Fee Bucket</h2>
                    <p>수수료 구간별 처리 블록 수 · 6.0 Gwei 이상 구간은 합산</p>
                </div>
            </div>

            {stats.length ? (
                <>
                    <div className="inclusion-chart-box">
                        <ResponsiveContainer width="100%" height="100%">
                            <BarChart data={chartData} margin={{ top: 20, right: 24, left: 10, bottom: 10 }}>
                                <CartesianGrid stroke="#2d3748" strokeDasharray="3 3" />
                                <XAxis dataKey="gasRange" tick={{ fill: "#cbd5e1" }} />
                                <YAxis allowDecimals={false} tick={{ fill: "#cbd5e1" }} label={{ value: "Transactions", angle: -90, position: "insideLeft", fill: "#94a3b8" }} />
                                <Tooltip content={<WaitBlockTooltip />} />
                                <Legend />
                                {waitBlockValues.map((waitBlock, index) => (
                                    <Bar
                                        key={waitBlock}
                                        dataKey={keyForWaitBlock(waitBlock)}
                                        name={`${waitBlock} blocks`}
                                        stackId="wait-blocks"
                                        fill={WAIT_BLOCK_COLORS[index % WAIT_BLOCK_COLORS.length]}
                                    />
                                ))}
                            </BarChart>
                        </ResponsiveContainer>
                    </div>

                    <div className="inclusion-summary-grid">
                        {stats.map(stat => (
                            <article className="inclusion-summary-card" key={stat.gasRange}>
                                <h3>{stat.gasRange}</h3>
                                <div className="inclusion-summary-values">
                                    <div>
                                        <span>평균 처리 블록</span>
                                        <strong>{stat.averageBlocks.toFixed(2)} blocks</strong>
                                    </div>
                                    <div>
                                        <span>평균 처리 시간</span>
                                        <strong>{stat.averageSeconds.toFixed(1)} sec</strong>
                                    </div>
                                </div>
                            </article>
                        ))}
                    </div>
                </>
            ) : (
                <div className="inclusion-empty">수수료 통계를 수신하면 구간별 포함 차트가 표시됩니다.</div>
            )}
        </section>
    );
};
