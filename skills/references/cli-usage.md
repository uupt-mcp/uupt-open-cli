# UU跑腿 CLI 使用说明

## 智能体执行原则

- 始终使用完整的二进制路径调用命令
- 解析标准输出中的标记（如 [SMS_SENT]、[PAYMENT_REQUIRED] 等）
- JSON 输出即为 API 原始响应，直接解析使用
- 出错时检查退出码：0=成功, 1=一般错误, 2=需要图片验证码
- 不要猜测参数值，始终使用用户提供或上一步返回的数据

## 安装路径与发现

- 二进制文件：`$HOME/.uupt-open-cli/uupt-open-cli`
- Windows：`%USERPROFILE%\.uupt-open-cli\uupt-open-cli.exe`
- 配置目录：`$HOME/.uupt-open-cli/configs/`
- 日志目录：`$HOME/.uupt-open-cli/logs/`
- 版本检查：`$HOME/.uupt-open-cli/uupt-open-cli --version`

## 配置

配置文件位于 `$HOME/.uupt-open-cli/configs/`：

| 文件 | 用途 | 修改权限 |
|------|------|---------|
| defaults.json | 内置凭证 | 只读 |
| config.json | 用户配置 | 可写（注册后自动生成） |

环境变量（优先级最高）：
- `UUPT_APP_ID` — 应用ID
- `UUPT_APP_SECRET` — 应用密钥
- `UUPT_OPEN_ID` — 用户授权ID
- `UUPT_API_URL` — API基础URL
- `UUPT_LOG_LEVEL` — 日志级别（DEBUG/INFO/WARN/ERROR，默认INFO）

优先级：环境变量 > config.json > defaults.json

## 命令格式

```bash
$HOME/.uupt-open-cli/uupt-open-cli <command> [flags]
```

全局选项：
- `--version` — 显示版本号
- `--list` — 列出所有支持的命令
- `--help` — 显示帮助

## 常用调用

### 注册（发送验证码）
```bash
$HOME/.uupt-open-cli/uupt-open-cli register --mobile="13800138000"
```

### 注册（指定IP地址）
```bash
$HOME/.uupt-open-cli/uupt-open-cli register --mobile="13800138000" --ip="1.2.3.4"
```

### 注册（提交验证码）
```bash
$HOME/.uupt-open-cli/uupt-open-cli register --mobile="13800138000" --sms-code="123456"
```

### 注册（带图片验证码）
```bash
$HOME/.uupt-open-cli/uupt-open-cli register --mobile="13800138000" --image-code="5678"
```

### 授权登录 / 状态 / 登出
```bash
$HOME/.uupt-open-cli/uupt-open-cli auth login
$HOME/.uupt-open-cli/uupt-open-cli auth status
$HOME/.uupt-open-cli/uupt-open-cli auth logout
```

### 订单询价（跑腿配送）
```bash
$HOME/.uupt-open-cli/uupt-open-cli price --from-address="郑州市金水区花园路1号" --to-address="郑州市二七区大学路100号" --city="郑州市"
```

### 订单询价（帮忙服务）
```bash
$HOME/.uupt-open-cli/uupt-open-cli price --from-address="郑州市金水区花园路1号" --order-type="help"
```

### 创建订单（跑腿配送）
```bash
$HOME/.uupt-open-cli/uupt-open-cli create --price-token="TOKEN_FROM_PRICE" --receiver-phone="13800138000"
```

### 创建订单（帮忙服务）
```bash
$HOME/.uupt-open-cli/uupt-open-cli create --price-token="TOKEN_FROM_PRICE" --receiver-phone="13800138000" --note="帮我搬一箱矿泉水到3楼"
```

### 创建订单（微信支付渠道）
```bash
$HOME/.uupt-open-cli/uupt-open-cli create --price-token="TOKEN_FROM_PRICE" --receiver-phone="13800138000" --channel="wechat"
```

### 查询订单
```bash
$HOME/.uupt-open-cli/uupt-open-cli detail --order-code="UU123456789"
```

### 查询订单列表
```bash
# 首次查询
$HOME/.uupt-open-cli/uupt-open-cli list --page-index=1

# 按收件人电话搜索
$HOME/.uupt-open-cli/uupt-open-cli list --page-index=1 --select-type=1 --select-note="13800138000"

# 继续翻页（参数取上次响应字段）
$HOME/.uupt-open-cli/uupt-open-cli list --page-index="2" --select-type="1" --select-note="13800138000" --query-year="2026" --year-page-index="2"
```

### 取消订单
```bash
$HOME/.uupt-open-cli/uupt-open-cli cancel --order-code="UU123456789" --reason="不需要了"
```

### 跑男追踪
```bash
$HOME/.uupt-open-cli/uupt-open-cli track --order-code="UU123456789"
```

### 领取优惠券（每日可领，重复领取返回当日记录）
```bash
$HOME/.uupt-open-cli/uupt-open-cli coupon
```

### 更新版本
```bash
$HOME/.uupt-open-cli/uupt-open-cli update
```

### 卸载
```bash
$HOME/.uupt-open-cli/uupt-open-cli uninstall
```

### 卸载（跳过确认）
```bash
$HOME/.uupt-open-cli/uupt-open-cli uninstall --force
```

## 输出标记参考

| 标记 | 退出码 | 后续数据 | 说明 |
|------|--------|---------|------|
| [REGISTRATION_REQUIRED] | 1 | 引导信息 | 需要先注册 |
| [SMS_SENT] | 0 | 无 | 验证码发送成功 |
| [IMAGE_CAPTCHA_REQUIRED] | 2 | IMAGE_DATA=base64... | 需要识别图片验证码 |
| [REGISTRATION_SUCCESS] | 0 | openId值 | 注册成功 |
| [REGISTRATION_FAILED] | 1 | 错误信息 | 注册失败 |
| [PAYMENT_REQUIRED] | 0 | ORDER_CODE=, PAYMENT_URL=, QRCODE_FILE= | 余额不足需支付 |
| [COUPON_RESULT] | 0 | NEWLY_CLAIMED=, COUPON_COUNT=，符合条件时附带 THURSDAY_JOIN_ABLE=, THURSDAY_QRCODE_URL=, THURSDAY_QRCODE_FILE= | 领券结果 |
| [UPDATE_AVAILABLE] | 0 | JSON(current,latest) | 有新版本可更新 |
| [FATAL] | 1 | 错误信息 | 致命配置错误 |
| [INFO] | 0 | 信息文本 | 一般信息提示 |
| [OK] | 0 | 成功文本 | 操作成功 |
| [ERROR] | 1 | 错误信息 | 操作失败 |
| [WARN] | 0 | 警告信息 | 警告，操作可能未完全成功 |

## 各命令参数参考

### register
| 参数 | 必填 | 说明 |
|------|------|------|
| --mobile | 是 | 手机号 |
| --sms-code | 否 | 短信验证码（提交授权时使用） |
| --image-code | 否 | 图片验证码（触发后需要） |
| --ip | 否 | 公网IP（默认自动检测） |

### auth login / status / logout
无额外参数。`auth login` 会在本机 `127.0.0.1` 启动授权页并在 stdout 打印一行 `http://127.0.0.1:<port>/login`；授权成功或已登录时输出 `Logged in as ...`（退出码 0）。`auth status` 未登录时退出码为 1。`auth logout` 删除本地 openId，未登录时也正常返回。

### price
| 参数 | 必填 | 说明 |
|------|------|------|
| --from-address | 是 | 发货地址（帮忙订单时填写帮忙地点） |
| --to-address | 配送必填 | 收货地址（帮忙订单时无需填写，自动使用发货地址） |
| --city | 否 | 城市名称（默认“郑州市”） |
| --order-type | 否 | 订单类型：send=跑腿配送（默认），help=帮忙服务 |

### create
| 参数 | 必填 | 说明 |
|------|------|------|
| --price-token | 是 | 询价token |
| --receiver-phone | 是 | 收件人手机号 |
| --channel | 否 | 支付渠道（wechat表示微信） |
| --note | 帮忙必填 | 帮忙内容描述（帮忙订单时必须填写） |

### detail
| 参数 | 必填 | 说明 |
|------|------|------|
| --order-code | 是 | 订单编号 |

### list
| 参数 | 必填 | 说明 |
|------|------|------|
| --page-index | 是 | 累计页码，首次查询传1，翻页传上次返回的nextPageIndex，跨年不重置 |
| --select-type | 否 | 搜索类型：1=收件人电话，4=收货地址 |
| --select-note | 否 | 类型1传收件人完整电话号码或连续数字片段，类型4传收货地址 |
| --query-year | 否 | 首次查询省略，翻页时传上次返回的nextQueryYear，与--year-page-index成对传递 |
| --year-page-index | 否 | 首次查询省略，翻页时传上次返回的nextYearPageIndex，与--query-year成对传递 |

输出为 API 原始 JSON，`body` 中额外包含 `displayTitle`、`displayTable`、`pageHint` 及中文字段的 `orderList`，按 `skills/SKILL.md` 场景七展示。

### cancel
| 参数 | 必填 | 说明 |
|------|------|------|
| --order-code | 是 | 订单编号 |
| --reason | 否 | 取消原因 |

### track
| 参数 | 必填 | 说明 |
|------|------|------|
| --order-code | 是 | 订单编号 |

### coupon
| 参数 | 必填 | 说明 |
|------|------|------|
| --source | 否 | 领取来源（决定可领哪些券包，默认1） |

### uninstall
| 参数 | 必填 | 说明 |
|------|------|------|
| --force / -y | 否 | 跳过确认提示 |

## 排查要点

- 确认二进制存在：`ls $HOME/.uupt-open-cli/uupt-open-cli`
- 确认版本：`$HOME/.uupt-open-cli/uupt-open-cli --version`
- 检查配置：`cat $HOME/.uupt-open-cli/configs/config.json`
- 查看日志：`cat $HOME/.uupt-open-cli/logs/uupt-open-cli.$(date +%Y-%m-%d).log`
- 网络问题：确认能访问 `https://api-open.uupt.com`
- 注册问题：删除 config.json 中的 openId 可重新注册
