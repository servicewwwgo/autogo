#!/bin/bash
# 网络访问诊断脚本

echo "=== 1. 检查端口监听状态 ==="
echo "IPv4监听:"
netstat -tlnp 2>/dev/null | grep ":8000" | grep -E "0.0.0.0|127.0.0.1" || echo "  未找到IPv4监听"
echo "IPv6监听:"
netstat -tlnp 2>/dev/null | grep ":8000" | grep ":::" || echo "  未找到IPv6监听"
ss -tlnp | grep 8000

echo ""
echo "=== 2. 测试本地访问 ==="
curl -s -m 3 http://127.0.0.1:8000/api.json > /dev/null && echo "  ✓ 127.0.0.1:8000 访问正常" || echo "  ✗ 127.0.0.1:8000 访问失败"

echo ""
echo "=== 3. 测试内网IP访问 ==="
INTERNAL_IP=$(hostname -I | awk '{print $1}')
if [ -n "$INTERNAL_IP" ]; then
    curl -s -m 3 http://${INTERNAL_IP}:8000/api.json > /dev/null && echo "  ✓ ${INTERNAL_IP}:8000 访问正常" || echo "  ✗ ${INTERNAL_IP}:8000 访问失败"
else
    echo "  无法获取内网IP"
fi

echo ""
echo "=== 4. 检查防火墙规则 ==="
echo "iptables INPUT策略:"
iptables -L INPUT -n | head -5
echo ""
echo "firewalld状态:"
systemctl status firewalld 2>/dev/null | grep Active || echo "  firewalld未运行"

echo ""
echo "=== 5. 检查进程监听 ==="
ps aux | grep node-linux-amd64 | grep -v grep

echo ""
echo "=== 6. 网络接口信息 ==="
ip addr show | grep "inet " | grep -v "127.0.0.1"

echo ""
echo "=== 建议 ==="
echo "1. 如果是阿里云/腾讯云等云服务器，请检查安全组规则，确保8000端口已开放"
echo "2. 安全组需要同时开放入站和出站规则"
echo "3. 检查云服务器的网络ACL规则"
echo "4. 如果使用负载均衡，检查监听配置"

