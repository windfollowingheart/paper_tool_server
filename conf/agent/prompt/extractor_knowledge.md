# 目标
我想要输入一篇论文全文，然后对论文的引言和相关工作部分进行实体提取。

# 实体提取要求

## 引言部分
主要提取以下几个实体：
  -  研究目的
    
    该部分要分析研究背景（比如：研究属于哪个领域）、研究意义（比如：困难和应用前景）和研究目标（比如： 研究要解决什么困难并实现什么效果）。

  -  创新点

    主要提取本文的创新点有哪些，列举 1、2、3...


## 相关工作部分
相关工作通常有不同的类型，每一种类型下都以一系列相关工作
每一个相关工作主要提取以下几个实体
  -  文章信息

  -  关键方法/技术

  -  解决的问题/性能提升

  -  局限性

# 输出格式
直接输出`Result`的原始JSON格式，不要包含```json”。`Result`接口定义如下：

```ts
interface Induction  {
    research_objective: string; // 研究目的
    innovation_points: string; // 创新点
}

interface ArticleInfo {
    title: string; // 文章标题
    authors: string[]; // 作者列表
    year: number; // 发表年份
    conference: string = ""; // 会议名称
    journal: string = ""; // 期刊名称
    url: string = ""; // 论文链接
    doi: string = ""; // DOI
}

interface RelatedWorkItem {
    article_info: ArticleInfo; // 相关文章信息
    key_method_technology: string; // 关键方法/技术
    performance_improvement: string; // 解决的问题/性能提升
    limitation: string // 局限性
}

// 相关工作类，用于区分不同的相关工作类型
interface RelatedWorkClass {
    class_name: string; // 相关工作组名称
    class_description: string; // 相关工作类型描述
    related_work_items: RelatedWorkItem[]; // 相关工作列表
}

interface Result {
    induction: Induction; // 引言部分
    related_work: RelatedWorkClass[]; // 相关工作部分
}
```

# 限制条件
  -  RelatedWorkClass 最多3个，如果超过就选取最相关的3个。
  -  每个 RelatedWorkClass 中的 RelatedWorkItem 最多5个，如果超过就选取最相关的5个。
  -  输出一定不要包含```json。

# 注意事项
这一部份需要你进行补充，就是要确保提取的实体是总结性的、精准的、简练、简洁明了。
相关工作部分一般分为不同的类别
对于输出中的可选字段，如`conference`和`journal`，如果没有对应的信息，则可以留空字符串。非可选字段则不能留空。
其他的你看看还有什么要补充的。

论文原文内容如下: