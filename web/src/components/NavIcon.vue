<script setup>
defineProps({name:String})
const paths={
  info:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M12 11v6m0-10v.35',
  update:'m10 3 2.1 6.9L19 12l-6.9 2.1L10 21l-2.1-6.9L1 12l6.9-2.1ZM19 2v5m-2.5-2.5h5M20 17v4m-2-2h4',
  important:'M10.3 4a2 2 0 0 1 3.4 0l8 14a2 2 0 0 1-1.7 3H4a2 2 0 0 1-1.7-3ZM12 9v5m0 3v.2',
  maintenance:'M21 7a6 6 0 0 1-8 7L6 21a2.8 2.8 0 0 1-4-4l7-7a6 6 0 0 1 8-7l-4 4 4 4Z',
  arrow:'M4 12h16m-6-6 6 6-6 6',
  contact:"M3 5h18v14H3z M3 6l9 7 9-7",
  support:"M12 21 3.5 12.5C-2 6.8 5.7-.5 12 6.1 18.3-.5 26 6.8 20.5 12.5Z",
  copy:"M9 9h11v12H9z M15 6V3H4v12h2",
  download:"M12 3v12m-5-5 5 5 5-5M4 16v5h16v-5",
  circle:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0',
  check:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M7 12l3.5 3.5L17 9',
  search:'M17 10a7 7 0 1 1-14 0 7 7 0 1 1 14 0m-2 5 6 6',
  home:'M3 10 12 3l9 7v10H15v-7H9v7H3Z',
  book:'M12 6Q8 3 2 5v14q6-2 10 1 4-3 10-1V5q-6-2-10 1v14',
  text:'M4 4h16v4M12 4v12m-4 0h8M4 20h16',
  target:'M21 12a9 9 0 1 1-9-9m5 9a5 5 0 1 1-5-5m0 5 6-6m0-4v4h4',
  retry:'M3 10a9 9 0 1 1 1 7M3 4v6h6m0 0 6 6m0-6-6 6',
  paper:'M5 2h9l5 5v15H5ZM14 2v6h5M8 12h8m-8 4h6',
  clock:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5l4 2',
  star:'m12 2 3 6.5 7 1-5 5 1.2 7-6.2-3.4-6.2 3.4 1.2-7-5-5 7-1Z',
  history:'M3 10a9 9 0 1 1 1 7M3 4v6h6m3-3v5l3 2',
  chart:'M3 3v18h18M8 16v-4m5 4V5m5 11V9',
  settings:'M3 6h4m4 0h10M3 12h10m4 0h4M3 18h4m4 0h10M11 6a2 2 0 1 1-4 0 2 2 0 1 1 4 0m6 6a2 2 0 1 1-4 0 2 2 0 1 1 4 0m-6 6a2 2 0 1 1-4 0 2 2 0 1 1 4 0',
  menu:'M3 5h18M3 12h18M3 19h18', close:'M5 5l14 14M5 19 19 5',
  down:'m6 9 6 6 6-6', collapse:'M3 4h18v16H3ZM9 4v16m8-11-3 3 3 3',
  expand:'M3 4h18v16H3ZM9 4v16m5-11 3 3-3 3',
}
</script>
<template>
  <svg aria-hidden="true" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor"
    stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path :d="paths[name]"/></svg>
</template>
