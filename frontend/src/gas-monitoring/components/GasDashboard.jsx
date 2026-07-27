import React, { useEffect, useState } from "react";
import { useGasWebSocket } from "../hooks/useGasWebSocket";
import { GasChart } from "./GasChart";
import { PredictCard } from "./PredictCard";
import { weiToGwei, formatTime } from "../utils/formatters";
import "../css/GasDashboard.css";

const WS_URL = "ws://localhost:8081/ws";
const MAX_HISTORY_COUNT = 20;

export const GasDashboard = () => {
    const { gasData, status } = useGasWebSocket(WS_URL);
    const [history, setHistory] = useState([]);

    useEffect(() => {
        if (!gasData) return;

        const predict = gasData.predict_result;
        const blockNumber = gasData.next_block_number;

        if (!blockNumber) return;

        const chartPoint = {
            blockNumber: Number(blockNumber),
            baseFee: Number(weiToGwei(gasData.next_base_fee)),
            market: Number(weiToGwei(predict?.market?.max_fee)),
            fast: Number(weiToGwei(predict?.fast?.max_fee)),
            urgent: Number(weiToGwei(predict?.urgent?.max_fee)),
            time: formatTime(gasData.updated_at.seconds * 1000)
        };

        setHistory(prev => {
            if (prev.some(item => item.blockNumber === chartPoint.blockNumber)) {
                return prev;
            }

            return [...prev, chartPoint].slice(-MAX_HISTORY_COUNT);
        });
    }, [gasData]);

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

                {gasData && (
                    <>
                        <PredictCard predictResult={gasData.predict_result} />
                        <GasChart history={history} />
                    </>
                )}
            </div>
        </div>
    );
};