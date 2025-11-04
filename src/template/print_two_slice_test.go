package template

import (
	"html/template"
	"os"
	"testing"
)

// PageData 定义了要传递给模板的数据结构
type PageData struct {
	First  []string
	Second []int
}

func TestPrint(t *testing.T) {
	// 准备并行数组数据
	data := PageData{
		First:  []string{"Apple", "Banana", "Cherry", "Date"},
		Second: []int{10, 20, 30, 40},
	}

	// 定义模板内容
	// 注意这里使用了 $.Second 来访问根上下文中的 Second 字段
	tmplContent := `
<!DOCTYPE html>
<html>
<head>
    <title>Parallel Array Iteration</title>
    <style>
        body { font-family: sans-serif; }
        ul { list-style-type: none; padding: 0; }
        li { margin-bottom: 5px; padding: 8px; border: 1px solid #eee; border-radius: 4px; }
    </style>
</head>
<body>
    <h1>Fruits and Numbers</h1>
    <ul>
        {{range $i, $e := .First}}
            <li>Item {{add $i 1}}: {{$e}} - Value: {{index $.Second $i}}</li>
        {{end}}
    </ul>
</body>
</html>`

	// 创建并解析模板
	// 为了在模板中使用 'add' 函数（$i+1），我们需要注册一个自定义函数
	tmpl := template.New("example").Funcs(template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	})
	tmpl, err := tmpl.Parse(tmplContent)
	if err != nil {
		panic(err)
	}

	// 执行模板并将结果输出到标准输出
	err = tmpl.Execute(os.Stdout, data)
	if err != nil {
		panic(err)
	}
}
