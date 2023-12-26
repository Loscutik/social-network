<script>
export default {
  data() {
    return {
      friends: [
        { name: 'John Doe', avatar: 'https://placekitten.com/32/32' },
        { name: 'Jane Smith', avatar: 'https://placekitten.com/32/32' },
        { name: 'David Johnson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Emily Davis', avatar: 'https://placekitten.com/32/32' },
        { name: 'Michael Wilson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Sarah Anderson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Brian Thompson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Olivia Martinez', avatar: 'https://placekitten.com/32/32' },
        { name: 'Christopher Robinson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Sophia Hall', avatar: 'https://placekitten.com/32/32' },
        { name: 'Daniel Miller', avatar: 'https://placekitten.com/32/32' },
        { name: 'Ava Garcia', avatar: 'https://placekitten.com/32/32' },
        { name: 'Matthew Lee', avatar: 'https://placekitten.com/32/32' },
        { name: 'Grace Brown', avatar: 'https://placekitten.com/32/32' },
        { name: 'Ethan Davis', avatar: 'https://placekitten.com/32/32' },
        { name: 'Chloe White', avatar: 'https://placekitten.com/32/32' },
        { name: 'Ryan Martinez', avatar: 'https://placekitten.com/32/32' },
        { name: 'Lily Taylor', avatar: 'https://placekitten.com/32/32' },
        { name: 'Jackson Wilson', avatar: 'https://placekitten.com/32/32' },
        { name: 'Emma Harris', avatar: 'https://placekitten.com/32/32' },
      ],
    };
  },
};
</script>

<template>
  <div class="bg-gray-100 border-gray-200 fixed right-0 mt-16">
        <!-- Friends List -->
        <div class="bg-[#ffffff]">
        <!-- Header -->
          <div class="flex bg-[#4a1eb3] items-center shadow-md pl-4 font-merriweather text-white h-12">
              <p class="font-medium">Friends</p>
          </div>
          <ul class="p-3 overflow-y-auto h-screen">
            <li v-for="(friend, index) in friends" :key="index" class="mb-2 flex items-center hover:bg-gray-300 transition duration-300 cursor-pointer">
              <img :src="friend.avatar" :alt="friend.name" class="mr-2 h-8 w-8 rounded-full"/>
              <p class="text-sm font-medium">{{ friend.name }}</p>
            </li>
          </ul>
        </div>
  </div>
</template>

<style scoped>
li:last-child {
    margin-bottom: 7rem;
}
::-webkit-scrollbar {
    width: 10px;
}
 
::-webkit-scrollbar-track {
    background: #f1f1f1;
}

::-webkit-scrollbar-thumb {
    background: #888;
    border-radius: 5px;
}

::-webkit-scrollbar-thumb:hover {
    background: #555;
}
</style>