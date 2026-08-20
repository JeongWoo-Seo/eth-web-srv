import {
    ResponsiveContainer,
    LineChart,
    Line,
    XAxis,
    YAxis,
    Tooltip,
    CartesianGrid,
    Legend
} from "recharts";

import "../css/GasChart.css";

const makeGapMarker = from => ({
    blockNumber: from,
    baseFee: null,
    market: null,
    fast: null,
    urgent: null,
    isGap: true
});

// 연결 gap 이 발생한 블록 범위에 null 데이터 포인트를 끼워넣어
// recharts 가 해당 구간의 선 연결을 끊도록 만든다.
const withGapBreaks = (history, gaps = []) => {
    if (!history.length || !gaps.length) return history;

    const sorted = [...history].sort((a, b) => a.blockNumber - b.blockNumber);
    const first = sorted[0].blockNumber;
    const last = sorted[sorted.length - 1].blockNumber;

    // 그래프에 표시되는 블록 범위 안쪽에 실제로 끊김이 생기는 gap 만 남긴다.
    const markers = gaps
        .map(gap => Number(gap?.fromBlock ?? 0))
        .filter(from => Number.isFinite(from) && from > first && from <= last)
        .sort((a, b) => a - b);

    if (!markers.length) return sorted;

    const result = [];
    let markerIndex = 0;

    for (const point of sorted) {
        while (markerIndex < markers.length && markers[markerIndex] <= point.blockNumber) {
            result.push(makeGapMarker(markers[markerIndex]));
            markerIndex += 1;
        }
        result.push(point);
    }

    while (markerIndex < markers.length) {
        result.push(makeGapMarker(markers[markerIndex]));
        markerIndex += 1;
    }

    return result;
};

const withBlockLabels = points => points.map((point, index) => {
    if (point.isGap) {
        return { ...point, blockLabel: "" };
    }

    return {
        ...point,
        blockLabel: index === 0 || point.blockNumber !== points[index - 1]?.blockNumber
            ? point.blockNumber
            : ""
    };
});

export const GasChart = ({ history = [], gaps = [] }) => {
    const chartData = withBlockLabels(withGapBreaks(history, gaps));

    return (
        <div className="chart-container">
            <h2>Gas Fee Trend</h2>
            <div className="chart-box">
                <ResponsiveContainer width="100%" height="100%">
                    <LineChart
                        data={chartData}
                        margin={{
                            top: 20,
                            right: 20,
                            left: 10,
                            bottom: 10
                        }}
                    >
                        <CartesianGrid stroke="#2d3748" strokeDasharray="3 3"/>
                        <XAxis dataKey="blockLabel" tick={{ fill: "#cbd5e1" }} />
                        <YAxis unit=" Gwei" tick={{ fill: "#cbd5e1" }} />
                        <Tooltip />
                        <Legend />
                        <Line
                            type="monotone"
                            dataKey="baseFee"
                            name="Base Fee"
                            stroke="#3b82f6"
                            strokeWidth={3}
                            dot={false}
                            activeDot={{ r: 6 }}
                            connectNulls={false}
                        />
                        <Line
                            type="monotone"
                            dataKey="market"
                            name="Market"
                            stroke="#22c55e"
                            strokeWidth={3}
                            dot={false}
                            activeDot={{ r: 6 }}
                            connectNulls={false}
                        />
                        <Line
                            type="monotone"
                            dataKey="fast"
                            name="Fast"
                            stroke="#f59e0b"
                            strokeWidth={3}
                            dot={false}
                            activeDot={{ r: 6 }}
                            connectNulls={false}
                        />
                        <Line
                            type="monotone"
                            dataKey="urgent"
                            name="Urgent"
                            stroke="#ef4444"
                            strokeWidth={3}
                            dot={false}
                            activeDot={{ r: 6 }}
                            connectNulls={false}
                        />
                    </LineChart>
                </ResponsiveContainer>
            </div>
        </div>
    );
};
