/**
 * Wei -> Gwei 변환
 */
export const weiToGwei = (wei) => {

  if (wei === null || wei === undefined) {
    return "0.00";
  }

  return (
    Number(wei) / 1e9
  ).toFixed(2);

};



/**
 * timestamp -> 시간 표시
 */
export const formatTime = (timestamp) => {

  if (!timestamp) {
    return "-";
  }


  const date =new Date(Number(timestamp));
  return date.toLocaleTimeString('ko-KR',{hour12: false});
};