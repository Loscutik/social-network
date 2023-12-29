<script setup>
    import { ref } from 'vue';
import { routerParams } from '../../js_modules/models/routeParamModel';
    const searchQuery = ref("")
    
</script>


<template>
    <div class="search">
        <input type="text" class="searchBox" v-model="searchQuery" @click="yes" placeholder="Search users and groups">
        <!-- <button v-if="searchQuery==''" class="material-icons">search</button> --> <!-- added this so that vue-router doesn't crash with empty string url parameter -->
        <div v-if="searchQuery!=''"></div>
        <router-link  :to="new routerParams('search', searchQuery)" class="material-icons">search</router-link>
    </div>
</template>

<style scoped>
.searchBox {
    color: black;
    border-radius: 10px;
}
.search {
  /* This bit sets up the horizontal layout */
  display:flex;
  flex-direction:row;
  /* This bit draws the box around it */
  padding: 1px;

  /* I've used padding so you can see the edges of the elements. */
}

input {
  width: 100%;
  /* Tell the input to use all the available space */
  flex-grow:2;
  /* And hide the input's outline, so the .search looks like the outline */
  border:none;
}

/* remove the input focus blue box, it will be in the wrong place. */

/* Add the focus effect to the .search so it contains the button */
input:focus-within { 
  background-color: 1px solid blue 
}

</style>
