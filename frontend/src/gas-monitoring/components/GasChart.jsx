import React from "react";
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

export const GasChart = ({ history = [] }) => {

    return (
        <div className="chart-container">

            <h2>Gas Fee Trend</h2>

            <div className="chart-box">

                <ResponsiveContainer width="100%" height="100%">

                    <LineChart
                        data={history}
                        margin={{
                            top: 20,
                            right: 20,
                            left: 10,
                            bottom: 10
                        }}
                    >

                        <CartesianGrid
                            stroke="#2d3748"
                            strokeDasharray="3 3"
                        />

                        <XAxis
                            dataKey="blockNumber"
                            tick={{ fill: "#cbd5e1" }}
                        />

                        <YAxis
                            unit=" Gwei"
                            tick={{ fill: "#cbd5e1" }}
                        />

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
                        />

                        <Line
                            type="monotone"
                            dataKey="market"
                            name="Market"
                            stroke="#22c55e"
                            strokeWidth={3}
                            dot={false}
                            activeDot={{ r: 6 }}
                        />

                        <Line
                            type="monotone"
                            dataKey="fast"
                            name="Fast"
                            stroke="#f59e0b"
                            strokeWidth={3}
                            dot={false}
                            activeDot={{ r: 6 }}
                        />

                        <Line
                            type="monotone"
                            dataKey="urgent"
                            name="Urgent"
                            stroke="#ef4444"
                            strokeWidth={3}
                            dot={false}
                            activeDot={{ r: 6 }}
                        />

                    </LineChart>

                </ResponsiveContainer>

            </div>

        </div>
    );
};