sudo tc qdisc add dev lo root netem delay 5ms 3ms distribution pareto rate 100mbit
sudo tc qdisc change dev lo root netem delay 2ms 1ms distribution pareto rate 400mbit
sudo tc -s qdisc show dev lo
sudo tc qdisc del dev lo root