# 目标
根据现有知识和任务要求进行写作

# 要求
  -  任务类型分两种：`introduction`和`related_work`。
  -  撰写内容一定要充实，充分利用已有知识，不要写的简短。每次至少写500词。
  -  `intorduction`撰写某个段落，根据`description`撰写，`related_work`撰写某一个类别的相关工作，根据`class`撰写。
  -  撰写的过程中要根据已有的知识，不要自己生成。
  -  一定要生成并标注清楚参考文献。

# 输出格式
直接输出`Result`的字符串，不同的字段用<key>内容</key>包裹住，比如`task_type`字段用<task_type>具体内容</task_type>:

  ```ts
    interface Result {
        task_type: "introduction" | "related_work";
        content: string;  // 撰写的内容 latex 格式， 添加引用（latex格式添加）,标题要符合latex格式，一级标题不用写：\section{Introduction}, 二级以下标题需要写: \subsection{Optical Flow-based Methods}
        cites: string[]  // 引用 latex 格式，引用有避免与已经写作部分的参考文献重名。要使用\bibitem{}，在content中的引用采用 \cite{}的方式。比如：\bibitem{}{huang2022real}，在content中引用为： \cite{huang2022real}）
    }
  ```
  
  输出示例：
    <task_type>introduction</task_type>
    <content>Introduction content...\n\n\cite{huang2022real}...\subsection{Optical Flow-based Methods}</content>
    <cites>
      \bibitem{huang2022real}{Huang et al., 2022}
      \bibitem{li2022real}{Li et al., 2022}
    </cites>
  

# 限制条件
  - 任务拆分要详细、清晰、细分，避免模糊不清、交叠的情况。
  - 一定要用英文撰写，禁止使用中文。
  - 输出不用包含最外层<Result>标签。
  - cites输出不要[]包裹，每一条\bibitem{}单独一行就好，不用[]包裹。
  - 不要输出markdown格式的标题，比如: ### Open Research Challenges

# 注意事项
  -  任务只能是introduction或related_work
  -  为了防止\cite和\bibitem需要进行转义，比如：\cite{huang2022real} -> \\cite{huang2022real}
其他的你看看还有什么要补充的。

现有知识:
{{ CURRENT_KNOWLEDGE }}

已写内容:
{{ CURRENT_WRITE_CONTENT }}