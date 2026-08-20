import { useCallback, useState } from "react";
import { useGasWebSocket } from "../hooks/useGasWebSocket";
import { GasChart } from "./GasChart";
import { InclusionStatsChart } from "./InclusionStatsChart";
import { PredictCard } from "./PredictCard";
import { MOCK_GAS_DATA, MOCK_GAS_HISTORY, MOCK_GAPS } from "../data/mockGasData";
import { weiToGwei, formatTime } from "../utils/formatters";
import "../css/GasDashboard.css";

const WS_URL = "ws://localhost:8081/ws";
const MAX_HISTORY_COUNT = 20;
const isMockMode = import.meta.env.DEV && (
    import.meta.env.VITE_USE_MOCK_DATA === "true" ||
    new URLSearchParams(window.location.search).get("mock") === "1"
);
const toChartPoint = data => {
    const predict = data.predict_result ?? data.predictResult;
    const blockNumber = data.next_block_number ?? data.nextBlockNumber;
    const updatedAt = data.updated_at ?? data.updatedAt;
    const baseFee = data.next_base_fee ?? data.nextBaseFee;
    const updatedAtSeconds = updatedAt?.seconds ?? updatedAt;

    if (!blockNumber) return null;

    return {
        blockNumber: Number(blockNumber),
        baseFee: Number(weiToGwei(baseFee)),
        market: Number(weiToGwei(predict?.market?.max_fee ?? predict?.market?.maxFee)),
        fast: Number(weiToGwei(predict?.fast?.max_fee ?? predict?.fast?.maxFee)),
        urgent: Number(weiToGwei(predict?.urgent?.max_fee ?? predict?.urgent?.maxFee)),
        time: formatTime(updatedAtSeconds ? Number(updatedAtSeconds) * 1000 : undefined)
    };
};
export const GasDashboard = () => {
    const [history, setHistory] = useState([]);



    const addHistoryPoint = useCallback((data) => {
        const chartPoint = toChartPoint(data);
        if (!chartPoint) return;

        setHistory(prev => {
            if (prev.some(item => item.blockNumber === chartPoint.blockNumber)) {
                return prev;
            }

            return [...prev, chartPoint].slice(-MAX_HISTORY_COUNT);
        });
    }, []);

    const replaceHistory = useCallback((data) => {
        const chartHistory = data
            .map(toChartPoint)
            .filter(Boolean)
            .slice(-MAX_HISTORY_COUNT);
        setHistory(chartHistory);
    }, []);

    const {
        gasData: liveGasData,
        feeStatistics: liveFeeStatistics,
        gaps: liveGaps,
        status: liveStatus
    } = useGasWebSocket(WS_URL, addHistoryPoint, !isMockMode, replaceHistory);
    const gasData = isMockMode ? MOCK_GAS_DATA : liveGasData;
    const feeStatistics = isMockMode ? null : liveFeeStatistics;
    const status = isMockMode ? "DEMO MODE" : liveStatus;
    const chartHistory = isMockMode ? MOCK_GAS_HISTORY : history;
    const gaps = isMockMode ? MOCK_GAPS : liveGaps;

    return (
        <div className="dashboard">
            <div className="dashboard-container">
                <header className="dashboard-header">
                    <div>
                        <h1>Ethereum Gas Predictor</h1>
                        <p>Real Time Gas Fee Prediction</p>
                    </div>

                    <div className="status">
                        {status}
                    </div>
                </header>

                {(gasData || feeStatistics) && (
                    <>
                        {gasData && (
                            <>
                                <PredictCard predictResult={gasData.predict_result ?? gasData.predictResult} />
                                <GasChart history={chartHistory} gaps={gaps} />
                            </>
                        )}
                        <InclusionStatsChart gasData={gasData} feeStatistics={feeStatistics} />
                    </>
                )}
        </div>
        </div>
    );
};
