# 目标
根据问题和现有知识列出一个写作规划，进行论文的引言+相关工作的撰写。

# 任务规划要求
  -  规划包含一个大纲模版和具体的任务。
  -  具体的任务分`introduction`和`related_work`两种类型。参考下文中的输出格式

# 输出格式
直接输出`Result`的原始JSON格式，不要包含```json”。`Result`接口定义如下：

  ```ts
    interface IntroductionTask {
        description: string; // 任务描述，比如"第一段要写什么（总结性的简短介绍）"
        index: number[]; // 段落序号，从1开始, 这里index的长度固定为1，比如第一段就是[1]，第二段就是[2]
    }
    interface RelatedWorkTask {
        class: string; // 相关工作的类别
        index: number[]; // 类别序号，从1开始, 如果是第一个大类的第一个子类，就为[1, 1]，如果是第一个大类的第二个子类，就为[1, 2]，如果是第二个大类的第一个子类，就为[2, 1]，如果是第二个大类的第二个子类的第一个子类，就为[2, 2, 1]，以此类推。
    }
    interface Task {
        task_type: "introduction" | "related_work"; // 只能是introduction或related_work
        task_detail: IntroductionTask | RelatedWorkTask;
    }

    type introductionDesc = string;

    interface RelatedWorkClass {
        class: string; // 相关工作章节标题（类名）
        sub_related_work: RelatedWorkClass[]; // 子类别
    }

    
    interface Result {
        tasks: Task[];
    }
  ```
    
   
  

# 限制条件
  - 任务拆分要详细、清晰、细分，避免模糊不清、交叠的情况。
  - 输出的`Result`一定要用英文，禁止使用中文。
  - 相关工作尽量不要细分子类型，确保一个类型就可以概括清楚。
  - 相关工作的主类型个数在1～3个。
  - 引言的类型在1～2个。

# 注意事项
  -  任务只能是introduction或related_work
  -  输出一定不要带有```json
  - 相关工作尽量不要细分子类型，确保一个类型就可以概括清楚。
  - 相关工作的主类型个数在1～3个。
  - 引言的类型在1～2个。
其他的你看看还有什么要补充的。

现有知识:
{{ CURRENT_KNOWLEDGE }}