package main

import (
	"fmt"
	maven "github.com/liwenson/pom_component_parsing"
	"github.com/liwenson/pom_component_parsing/model"
	"github.com/liwenson/pom_component_parsing/utils"
	"log"
	"time"
)

func main() {
	dir := "workspace/platform-promotion-center"
	modules, e := maven.ScanMavenProject(dir)
	if e != nil {
		log.Fatalf("组件解析失败 %v", e)
	} else {
		log.Println("组件解析结束")
	}

	var components []model.Component
	for _, m := range modules {
		components = append(components, m.ComponentList()...)
	}

	// 使用 MergeComponents 合并组件，优先保留直接依赖，并合并模块列表
	components = utils.MergeComponents(components)

	// 打印特定组件的详细信息
	for _, component := range components {
		if component.CompName == "org.mapstruct:mapstruct" {
			fmt.Println("\n=== org.mapstruct:mapstruct 详细信息 ===")
			fmt.Printf("组件: %s:%s\n", component.CompName, component.CompVersion)
			fmt.Printf("是否直接依赖: %v\n", component.IsDirectDependency)
			fmt.Printf("依赖模块数: %d\n", len(component.DependentModules))
			fmt.Printf("依赖模块: %v\n", component.DependentModules)
		}
	}

	// 打印所有直接依赖
	fmt.Println("\n=== 直接依赖列表 ===")
	directCount := 0
	for _, component := range components {
		if component.IsDirectDependency {
			directCount++
			fmt.Printf("[%d] %s:%s\n", directCount, component.CompName, component.CompVersion)
			if len(component.DependentModules) > 0 {
				fmt.Printf("    依赖模块: %v\n", component.DependentModules)
			}
		}
	}

	// 统计
	fmt.Println("\n=== 统计信息 ===")
	fmt.Println("总组件数:", len(components))
	fmt.Println("直接依赖数:", directCount)
	fmt.Println("间接依赖数:", len(components)-directCount)

	// 打印被最多模块依赖的组件
	fmt.Println("\n=== 被最多模块依赖的组件（前5个）===")
	topComponents := make([]struct {
		component model.Component
		count     int
	}, 0, len(components))
	for _, comp := range components {
		item := struct {
			component model.Component
			count     int
		}{
			component: comp,
			count:     len(comp.DependentModules),
		}
		topComponents = append(topComponents, item)
	}
	// 简单排序（冒泡）
	for i := 0; i < len(topComponents)-1 && i < 5; i++ {
		for j := i + 1; j < len(topComponents); j++ {
			if topComponents[i].count < topComponents[j].count {
				topComponents[i], topComponents[j] = topComponents[j], topComponents[i]
			}
		}
	}
	limit := len(topComponents)
	if limit > 5 {
		limit = 5
	}
	for i := 0; i < limit; i++ {
		fmt.Printf("%d. %s:%s (被 %d 个模块依赖)\n",
			i+1, topComponents[i].component.CompName, topComponents[i].component.CompVersion, topComponents[i].count)
	}

	fmt.Println("\nEnd:", time.Now())

}
