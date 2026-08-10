import { weiToGwei } from "../utils/formatters";
import "../css/PredictCard.css";

export const PredictCard = ({ predictResult }) => {
    if (!predictResult) return null;

    const cards = [
        {
            title: "Market",
            type: "market",
            value: predictResult.market
        },
        {
            title: "Fast",
            type: "fast",
            value: predictResult.fast
        },
        {
            title: "Urgent",
            type: "urgent",
            value: predictResult.urgent
        }
    ];

    return (
        <div className="predict-container">
            {cards.map(card => (
                <div key={card.title} className="predict-card">
                    <div className="predict-title">
                        {card.title}
                    </div>

                    <div className={`predict-value ${card.type}`}>
                        {weiToGwei(card.value?.max_fee ?? card.value?.maxFee)}
                        <span>Gwei</span>
                    </div>

                    <div className="priority">
                        Priority Fee : {weiToGwei(card.value?.priority_fee ?? card.value?.priorityFee)} Gwei
                    </div>
                </div>
            ))}
        </div>
    );
};
