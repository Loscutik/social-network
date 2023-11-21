<template>
    <button @click="openChat">Open Chat</button>
  </template>
  
  <script>
  export default {
    methods: {
      openChat() {
        this.$emit('open-chat');
      },
    },
  };
  </script>