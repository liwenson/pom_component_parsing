package pom_component_parsing

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/liwenson/pom_component_parsing/model"
)

// Dependency 表示一个Maven依赖项，包含坐标信息、子依赖和作用域。
type Dependency struct {
	Coordinate
	Children []Dependency `json:"children,omitempty"` // 子依赖列表
	Scope    string       `json:"scope"`              // 依赖作用域
}

// IsZero 判断Dependency是否为空，即没有子依赖且关键字段为nil。
func (d Dependency) IsZero() bool {
	return len(d.Children) == 0 && d.ArtifactId == "" && d.GroupId == "" && d.Version == ""
}

// String 返回Dependency的字符串表示，包括坐标和子依赖。
func (d Dependency) String() string {
	return fmt.Sprintf("%v: %v", d.Coordinate, d.Children)
}

// ScanMavenProject 扫描指定目录下的Maven项目，返回模块列表或错误。
func ScanMavenProject(dir string) ([]model.Module, error) {
	var modules []model.Module
	var deps *DepsMap

	// 检查Maven命令是否可用，若不可用则跳过扫描
	mvnCmdInfo, err := CheckMvnCommand()
	if err != nil {
		log.Println("检查Maven命令时出错:", err)
	} else {
		// 使用Maven插件命令扫描依赖
		deps, err = ScanDepsByPluginCommand(dir, mvnCmdInfo)
		if err != nil {
			log.Println("使用插件命令扫描依赖时出错:", err)
		}
	}

	// 如果依赖映射为空，返回检查错误
	if deps == nil {
		return nil, ErrInspection
	}

	// 遍历所有依赖项，构建模块信息
	for _, entry := range deps.ListAllEntries() {
		modules = append(modules, model.Module{
			PackageManager: "maven",
			ModuleName:     entry.coordinate.Name(),
			ModuleVersion:  entry.coordinate.Version,
			ModulePath:     filepath.Join(dir, entry.relativePath),
			Dependencies:   convDeps(entry.children),
		})
	}

	return modules, nil
}

// convDeps 将内部的Dependency切片转换为模型层的DependencyItem切片。
// 传入的deps为直接依赖，其子依赖为间接依赖
func convDeps(deps []Dependency) []model.DependencyItem {
	// 预分配切片容量，避免多次内存分配
	rs := make([]model.DependencyItem, 0, len(deps))
	for _, it := range deps {
		d := _convDep(it, true) // 标记为直接依赖
		if d == nil {
			continue
		}
		rs = append(rs, *d)
	}
	return rs
}

// _convDep 辅助函数，将单个Dependency转换为模型层的DependencyItem。
// 使用迭代方式避免深层依赖树的递归栈溢出风险
// isDirect: 标识是否为直接依赖
func _convDep(dep Dependency, isDirect bool) *model.DependencyItem {
	// 如果Dependency为空，返回nil
	if dep.IsZero() {
		return nil
	}

	// 创建DependencyItem并填充基本信息
	d := &model.DependencyItem{
		Component: model.Component{
			CompName:           dep.Name(),
			CompVersion:        dep.Version,
			IsDirectDependency: isDirect, // 设置是否为直接依赖
			EcoRepo:            EcoRepo,
		},
		IsOnline:   model.IsOnlineTrue(),
		MavenScope: dep.Scope,
	}

	// 根据作用域决定是否为在线依赖
	if d.MavenScope == "test" || d.MavenScope == "provided" || d.MavenScope == "system" {
		d.IsOnline.SetOnline(false)
	}

	// 使用迭代方式处理子依赖，避免深层依赖树的递归栈溢出
	type depItem struct {
		dep      Dependency
		parent   *model.DependencyItem
		isDirect bool // 当前依赖项是否为直接依赖
	}

	// 使用栈结构进行迭代，子依赖均为间接依赖
	stack := make([]depItem, 0, len(dep.Children))
	for _, child := range dep.Children {
		stack = append(stack, depItem{dep: child, parent: d, isDirect: false})
	}

	for len(stack) > 0 {
		// 弹出栈顶元素
		n := len(stack) - 1
		item := stack[n]
		stack = stack[:n]

		// 跳过空依赖
		if item.dep.IsZero() {
			continue
		}

		// 转换当前依赖
		childDep := &model.DependencyItem{
			Component: model.Component{
				CompName:           item.dep.Name(),
				CompVersion:        item.dep.Version,
				IsDirectDependency: item.isDirect, // 间接依赖设置为false
				EcoRepo:            EcoRepo,
			},
			IsOnline:   model.IsOnlineTrue(),
			MavenScope: item.dep.Scope,
		}

		// 根据作用域决定是否为在线依赖
		if childDep.MavenScope == "test" || childDep.MavenScope == "provided" || childDep.MavenScope == "system" {
			childDep.IsOnline.SetOnline(false)
		}

		// 添加到父依赖的子依赖列表
		item.parent.Dependencies = append(item.parent.Dependencies, *childDep)

		// 将子依赖的子节点压入栈中，均为间接依赖
		for _, grandChild := range item.dep.Children {
			stack = append(stack, depItem{dep: grandChild, parent: childDep, isDirect: false})
		}
	}

	return d
}

// EcoRepo 定义了生态系统和仓库信息，用于DependencyItem。
var EcoRepo = model.EcoRepo{
	Ecosystem: "maven",
}

// ErrInspection 表示依赖检查失败的错误。
var ErrInspection = fmt.Errorf("依赖检查失败")
