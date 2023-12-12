<template>
    <button @click="openChat" class="fixed right-10 bottom-10">Open Chat</button>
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