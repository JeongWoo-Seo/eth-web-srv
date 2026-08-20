export const MOCK_GAS_DATA = {
    next_block_number: "23100428",
    next_base_fee: "28500000000",
    predict_result: {
        market: { priority_fee: "1200000000", max_fee: "29700000000" },
        fast: { priority_fee: "2400000000", max_fee: "30900000000" },
        urgent: { priority_fee: "3800000000", max_fee: "32300000000" }
    },
    inclusion_stats: [
        {
            gas_range: "20–25 Gwei",
            tx_count: 186,
            total_wait_blocks: 558,
            total_wait_seconds: 6696,
            wait_block_count: [{ wait_block: 3, tx_count: 186 }]
        },
        {
            gas_range: "25–30 Gwei",
            tx_count: 334,
            total_wait_blocks: 422,
            total_wait_seconds: 5064,
            wait_block_count: [
                { wait_block: 1, tx_count: 246 },
                { wait_block: 2, tx_count: 88 }
            ]
        },
        {
            gas_range: "30–35 Gwei",
            tx_count: 418,
            total_wait_blocks: 223,
            total_wait_seconds: 2676,
            wait_block_count: [
                { wait_block: 0, tx_count: 195 },
                { wait_block: 1, tx_count: 223 }
            ]
        },
        {
            gas_range: "35–40 Gwei",
            tx_count: 297,
            total_wait_blocks: 94,
            total_wait_seconds: 1128,
            wait_block_count: [
                { wait_block: 0, tx_count: 203 },
                { wait_block: 1, tx_count: 94 }
            ]
        },
        {
            gas_range: "40+ Gwei",
            tx_count: 141,
            total_wait_blocks: 23,
            total_wait_seconds: 276,
            wait_block_count: [
                { wait_block: 0, tx_count: 118 },
                { wait_block: 1, tx_count: 23 }
            ]
        }
    ]
};

// 23100425 블록을 의도적으로 누락해 연결 gap 이 발생한 상황을 재현한다.
export const MOCK_GAS_HISTORY = [
    { blockNumber: 23100423, baseFee: 26.1, market: 27.4, fast: 28.8, urgent: 30.1, time: "12:00" },
    { blockNumber: 23100424, baseFee: 26.7, market: 28.0, fast: 29.4, urgent: 30.7, time: "12:01" },
    { blockNumber: 23100426, baseFee: 27.9, market: 29.1, fast: 30.5, urgent: 31.8, time: "12:03" },
    { blockNumber: 23100427, baseFee: 28.3, market: 29.5, fast: 30.9, urgent: 32.2, time: "12:04" },
    { blockNumber: 23100428, baseFee: 28.5, market: 29.7, fast: 30.9, urgent: 32.3, time: "12:05" }
];

export const MOCK_GAPS = [
    { fromBlock: 23100425, toBlock: 23100425, reason: "RECONNECT" }
];
