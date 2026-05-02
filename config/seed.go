package config

import (
	"ai-blog/model"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedData(db *gorm.DB) error {
	// 检查是否已有数据
	var count int64
	db.Model(&model.User{}).Count(&count)
	if count > 0 {
		log.Println("Database already has data, skipping seed")
		return nil
	}

	log.Println("Seeding database with sample data...")

	// 创建示例用户
	users := []model.User{
		{
			Username: "admin",
			Email:    "admin@example.com",
			Password: hashPassword("123456"),
			Bio:      "AI Blog 管理员，热爱技术分享",
			Role:     "admin",
		},
		{
			Username: "zhangsan",
			Email:    "zhangsan@example.com",
			Password: hashPassword("123456"),
			Bio:      "前端开发工程师，专注于Vue和React",
			Role:     "user",
		},
		{
			Username: "lisi",
			Email:    "lisi@example.com",
			Password: hashPassword("123456"),
			Bio:      "后端开发者，Go语言爱好者",
			Role:     "user",
		},
		{
			Username: "wangwu",
			Email:    "wangwu@example.com",
			Password: hashPassword("123456"),
			Bio:      "全栈工程师，喜欢探索新技术",
			Role:     "user",
		},
	}

	for i := range users {
		if err := db.Create(&users[i]).Error; err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}
	}
	log.Printf("Created %d users\n", len(users))

	// 创建示例文章
	articles := []model.Article{
		{
			Title:       "Go语言入门指南：从零开始学习Golang",
			Content:     goTutorialContent,
			Summary:     "本文将带你从零开始学习Go语言，包括基础语法、并发编程、标准库使用等内容，适合初学者快速入门。",
			Status:      "published",
			ViewCount:   1256,
			UserID:      1,
			CoverImage:  "https://images.unsplash.com/photo-1623479322729-28b25c16b011?w=800",
		},
		{
			Title:       "Vue3 + TypeScript 实战：构建现代化前端应用",
			Content:     vueTutorialContent,
			Summary:     "深入讲解Vue3 Composition API与TypeScript的结合使用，通过实战项目带你掌握现代化前端开发技术。",
			Status:      "published",
			ViewCount:   892,
			UserID:      2,
			CoverImage:  "https://images.unsplash.com/photo-1633356122544-f134324a6cee?w=800",
		},
		{
			Title:       "人工智能时代：ChatGPT如何改变我们的工作方式",
			Content:     aiContent,
			Summary:     "探讨ChatGPT等AI工具对各行各业的影响，以及如何在工作中有效利用AI提升效率。",
			Status:      "published",
			ViewCount:   2341,
			UserID:      1,
			CoverImage:  "https://images.unsplash.com/photo-1677442136019-21780ecad995?w=800",
		},
		{
			Title:       "微服务架构设计：从单体到分布式的演进之路",
			Content:     microservicesContent,
			Summary:     "详细介绍微服务架构的设计原则、技术选型以及从单体应用迁移到微服务的实践经验。",
			Status:      "published",
			ViewCount:   567,
			UserID:      3,
			CoverImage:  "https://images.unsplash.com/photo-1451187580459-43490279c0fa?w=800",
		},
		{
			Title:       "Docker与Kubernetes：容器化部署完全指南",
			Content:     dockerContent,
			Summary:     "从零开始学习Docker容器技术和Kubernetes编排，掌握云原生应用部署的核心技能。",
			Status:      "published",
			ViewCount:   445,
			UserID:      3,
			CoverImage:  "https://images.unsplash.com/photo-1667372393119-c8f473882e8e?w=800",
		},
		{
			Title:       "我的2024年技术学习计划（草稿）",
			Content:     draftContent,
			Summary:     "",
			Status:      "draft",
			ViewCount:   0,
			UserID:      1,
			CoverImage:  "",
		},
		{
			Title:       "React Hooks深度解析：useEffect使用技巧",
			Content:     reactHooksContent,
			Summary:     "深入理解React Hooks中的useEffect，掌握依赖项管理、清理函数等高级用法。",
			Status:      "published",
			ViewCount:   723,
			UserID:      2,
			CoverImage:  "https://images.unsplash.com/photo-1633356122102-3fe601e05bd2?w=800",
		},
		{
			Title:       "数据库优化实战：MySQL性能调优指南",
			Content:     mysqlContent,
			Summary:     "分享MySQL数据库性能优化的实战经验，包括索引优化、查询优化、配置调优等内容。",
			Status:      "published",
			ViewCount:   334,
			UserID:      3,
			CoverImage:  "https://images.unsplash.com/photo-1544383835-bda2bc66a55d?w=800",
		},
	}

	for i := range articles {
		if err := db.Create(&articles[i]).Error; err != nil {
			return fmt.Errorf("failed to create article: %w", err)
		}
	}
	log.Printf("Created %d articles\n", len(articles))

	log.Println("Database seeding completed successfully!")
	return nil
}

func hashPassword(password string) string {
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashed)
}

// 示例文章内容
var goTutorialContent = `# Go语言入门指南

Go语言（又称Golang）是由Google开发的一种静态强类型、编译型语言。它结合了动态语言的开发效率和静态语言的性能优势。

## 为什么选择Go语言？

1. **简单易学** - 语法简洁，关键字只有25个
2. **高性能** - 编译型语言，执行效率高
3. **并发支持** - 原生支持goroutine和channel
4. **丰富的标准库** - 内置网络、HTTP、JSON等库
5. **快速编译** - 编译速度极快

## 基础语法示例

` + "```go" + `
package main

import "fmt"

func main() {
    // 变量声明
    name := "World"
    
    // 函数调用
    fmt.Printf("Hello, %s!\n", name)
}
` + "```" + `

## 并发编程

Go语言的goroutine让并发编程变得简单：

` + "```go" + `
func main() {
    go func() {
        fmt.Println("这是在一个goroutine中执行")
    }()
    
    time.Sleep(time.Second)
}
` + "```" + `

## 总结

Go语言是云原生时代的理想选择，Docker、Kubernetes等知名项目都是使用Go开发的。希望这篇指南能帮助你快速入门Go语言！
`

var vueTutorialContent = `# Vue3 + TypeScript 实战

Vue3带来了Composition API，配合TypeScript可以构建更加健壮的前端应用。

## Composition API 优势

- 更好的代码组织
- 更好的类型推断
- 更好的逻辑复用

## 基础示例

` + "```vue" + `
<script setup lang="ts">
import { ref, computed } from 'vue'

interface User {
  name: string
  age: number
}

const user = ref<User>({
  name: '张三',
  age: 25
})

const greeting = computed(() => {
  return ` + "`" + `你好，${user.value.name}` + "`" + `
})
</script>
` + "```" + `

## 总结

Vue3 + TypeScript 是现代化前端开发的最佳实践之一。
`

var aiContent = `# 人工智能时代

ChatGPT等大语言模型的出现，正在深刻改变我们的工作方式。

## AI的应用场景

1. **代码辅助** - GitHub Copilot等工具
2. **内容创作** - 文章撰写、文案生成
3. **数据分析** - 快速处理和解读数据
4. **客户服务** - 智能客服机器人

## 如何与AI协作

- 明确指令，提供上下文
- 批判性思维，验证结果
- 持续学习，掌握提示词工程

## 未来展望

AI不会取代人类，但会使用AI的人将取代不会使用AI的人。
`

var microservicesContent = `# 微服务架构设计

微服务架构是一种将单体应用拆分为多个小型服务的方法。

## 核心原则

- 单一职责
- 独立部署
- 去中心化治理
- 容错设计

## 技术栈选择

| 组件 | 推荐技术 |
|------|---------|
| 服务注册发现 | Consul, etcd |
| 配置中心 | Apollo, Nacos |
| 网关 | Kong, Envoy |
| 监控 | Prometheus, Grafana |

## 迁移策略

建议采用绞杀者模式，逐步替换单体应用。
`

var dockerContent = `# Docker与Kubernetes指南

容器化技术已经成为现代应用部署的标准。

## Docker基础

` + "```dockerfile" + `
FROM golang:1.21-alpine
WORKDIR /app
COPY . .
RUN go build -o main .
CMD ["./main"]
` + "```" + `

## Kubernetes核心概念

- Pod：最小部署单元
- Service：服务发现和负载均衡
- Deployment：声明式应用管理
- Ingress：外部访问入口

## 最佳实践

1. 镜像分层优化
2. 健康检查配置
3. 资源限制设置
4. 日志集中收集
`

var draftContent = `# 我的2024年技术学习计划

## 待完善内容...

- 深入学习Go语言
- 掌握Kubernetes
- 学习Rust语言
- 了解WebAssembly

（这是一篇草稿文章）
`

var reactHooksContent = `# React Hooks深度解析

useEffect是React中最常用的Hook之一。

## 基本用法

` + "```jsx" + `
useEffect(() => {
  // 副作用逻辑
  console.log('组件挂载或更新')
  
  return () => {
    // 清理函数
    console.log('组件卸载')
  }
}, [依赖项])
` + "```" + `

## 常见陷阱

1. 忘记添加依赖项
2. 无限循环问题
3. 闭包陷阱

## 最佳实践

- 将副作用拆分为多个useEffect
- 使用自定义Hook封装逻辑
- 合理使用useCallback和useMemo
`

var mysqlContent = `# MySQL性能调优指南

数据库性能优化是后端开发的重要技能。

## 索引优化

### 索引设计原则

1. 选择性高的列优先
2. 最左前缀原则
3. 避免过多索引
4. 定期分析慢查询

## 查询优化

` + "```sql" + `
-- 使用EXPLAIN分析查询
EXPLAIN SELECT * FROM users WHERE email = 'test@example.com';

-- 避免SELECT *
SELECT id, name FROM users WHERE status = 1;
` + "```" + `

## 配置优化

关键参数调整：
- innodb_buffer_pool_size
- max_connections
- query_cache_size

## 监控工具

- MySQL Workbench
- Percona Toolkit
- Prometheus + mysqld_exporter
`
