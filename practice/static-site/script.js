// 根据 id 找到页面上的按钮元素
const button = document.getElementById("theme-button");

// 当按钮被点击时，执行箭头函数里的代码
button.addEventListener("click", () => {
    // 切换 body 的 dark 类：原来没有就加上，原来有就移除
    document.body.classList.toggle("dark");

    // 根据当前是否处于深色模式，修改按钮上的文字
    if (document.body.classList.contains("dark")) {
        button.textContent = "切换浅色模式";
    } else {
        button.textContent = "切换深色模式";
    }
});

const helloButton=document.getElementById("hello-button");
const greeting=document.getElementById("greeting");

helloButton.addEventListener("click",async()=>{
    greeting.textContent="请求中...";

    try{
        const response = await fetch("/hello?name=Aiying")
        ;
        if(!response.ok){
            throw new Error("HTTP"+response.status)
        }

        const data=await response.json();

        greeting.textContent=data.message;
    }catch(error){
        greeting.textContent="请求失败,"+error.message;
    }
});