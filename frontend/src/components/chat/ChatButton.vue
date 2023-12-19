<template>
    <button @click="openChatWindow" class="fixed right-10 bottom-10">Open Chat</button>
</template>

<script>
export default {
  methods: {
    openChatWindow() {
      this.$emit('open-chat');
    },
  },
};
</script>