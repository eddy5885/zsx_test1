# zsx_test1

一个简单的 Go 数学库，支持基本的算术运算。

## 作为包使用 (go get)

```bash
go get github.com/eddy5885/zsx_test1
```

在你的代码中导入使用：

```go
package main

import (
	"fmt"
	"github.com/eddy5885/zsx_test1"
)

func main() {
	result := zsx_test1.Add(5, 3)
	fmt.Println(result) // 输出: 8
}
```

## 作为命令行工具使用 (go install)

```bash
go install github.com/eddy5885/zsx_test1/cmd/zsx-tool@latest
```

使用工具：

```bash
# 加法
zsx-tool -op add -a 5 -b 3

# 减法
zsx-tool -op subtract -a 10 -b 4

# 乘法
zsx-tool -op multiply -a 6 -b 7
```

## 功能

- `Add(a, b int)` - 返回两个数的和
- `Subtract(a, b int)` - 返回两个数的差
- `Multiply(a, b int)` - 返回两个数的积
