<template>
  <router-view />
</template>

<style>
body {
  margin: 0;
  padding: 0;
  font-family: 'Helvetica Neue', Helvetica, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

html, body, #app {
  height: 100%;
  width: 100%;
}

* {
  box-sizing: border-box;
}

/* 修复输入框问题 */
.el-input__wrapper {
  position: relative !important;
  z-index: 100 !important;
  box-shadow: 0 0 0 1px #dcdfe6 inset !important;
}

.el-input__inner {
  position: relative !important;
  z-index: 101 !important;
  background-color: #fff !important;
  border: none !important;
}

input, textarea {
  position: relative !important;
  z-index: 101 !important; 
}
</style> 