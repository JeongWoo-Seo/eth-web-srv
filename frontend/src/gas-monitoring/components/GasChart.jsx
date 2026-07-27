import React from "react";
import {
    ResponsiveContainer,
    AreaChart,
    Area,
    XAxis,
    YAxis,
    Tooltip,
    CartesianGrid,
    Legend
} from "recharts";
import "../css/GasChart.css";

export const GasChart=({
    history=[]
})=>{
    return (
        <div className="chart-container">
            <h2>
                Gas Fee Trend
            </h2>

            <div className="chart-box">
                <ResponsiveContainer width="100%" height="100%">
                    <AreaChart data={history}>
                        <CartesianGrid strokeDasharray="33"/>
                        <XAxis dataKey="blockNumber"/>
                        <YAxis unit=" Gwei"/>
                        <Tooltip />
                        <Legend />
                        <Area type="monotone" dataKey="baseFee" name="Base Fee" />
                        <Area type="monotone" dataKey="market" name="Market" />
                        <Area type="monotone" dataKey="fast" name="Fast" />
                        <Area type="monotone" dataKey="urgent" name="Urgent" />
                    </AreaChart>
                </ResponsiveContainer>
            </div>
        </div>
    );
};