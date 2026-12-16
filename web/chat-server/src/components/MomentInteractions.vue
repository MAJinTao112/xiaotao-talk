<script setup>
import { computed, shallowRef } from "vue";
import { StarFilled } from "@element-plus/icons-vue";
import { momentLikeNames } from "@/utils/momentNotifications.js";

const props = defineProps({
  likes: { type: Array, required: true },
  comments: { type: Array, required: true },
  focusComment: { type: String, default: "" },
});
const allLikes = shallowRef(false);
const allComments = shallowRef(false);
const showAllComments = computed(() => allComments.value || Boolean(props.focusComment));
const commentsToShow = computed(() => showAllComments.value ? props.comments : props.comments.slice(-3));
const likeSummary = computed(() => momentLikeNames(props.likes.map((item) => item.nickname)));
</script>

<template>
  <section v-if="likes.length || comments.length" class="moment-social" aria-label="动态互动">
    <div v-if="likes.length" class="moment-social-likes">
      <StarFilled class="moment-star" aria-hidden="true" />
      <span>{{ likeSummary }}赞了</span>
      <button v-if="likes.length > 2" type="button" class="moment-social-button" :aria-expanded="allLikes" @click="allLikes = !allLikes">
        {{ allLikes ? "收起名单" : "查看名单" }}
      </button>
    </div>
    <ul v-if="allLikes && likes.length > 2" class="moment-social-names" aria-label="点赞者">
      <li v-for="person in likes" :key="person.user_id">{{ person.nickname }}</li>
    </ul>
    <ul v-if="commentsToShow.length" class="moment-social-comments">
      <li
        v-for="comment in commentsToShow" :id="`moment-comment-${comment.uuid}`" :key="comment.uuid"
        class="moment-social-comment" :class="{ 'moment-social-comment--focus': focusComment === comment.uuid }" tabindex="-1"
      >
        <div><strong>{{ comment.nickname }}：</strong><span>{{ comment.content }}</span></div>
        <time :datetime="comment.created_at">{{ comment.created_at }}</time>
      </li>
    </ul>
    <button
      v-if="comments.length > 3 && !focusComment" type="button" class="moment-social-button moment-comments-toggle"
      :aria-expanded="showAllComments" @click="allComments = !allComments"
    >
      {{ showAllComments ? "收起评论" : `查看全部 ${comments.length} 条评论` }}
    </button>
  </section>
</template>

<style scoped>
.moment-social { padding: 10px 12px; border: 1px solid #eee1d5; border-radius: 13px; background: #fff9f2; color: #4d392d; font-size: 13px; }
.moment-social-likes { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; min-height: 32px; overflow-wrap: anywhere; }
.moment-star { color: #99512f; width: 16px; height: 16px; flex: none; }
.moment-social-button { border: 0; background: transparent; color: #874324; cursor: pointer; padding: 4px 6px; font: inherit; font-weight: 650; min-height: 32px; }
.moment-social-button:hover { text-decoration: underline; }
.moment-social-names, .moment-social-comments { list-style: none; padding: 0; }
.moment-social-names { display: flex; flex-wrap: wrap; gap: 6px; padding: 4px 0 6px; }
.moment-social-names li { max-width: 100%; overflow-wrap: anywhere; background: #f5e4d7; padding: 3px 7px; border-radius: 7px; }
.moment-social-comments { margin: 3px 0; }
.moment-social-likes ~ .moment-social-comments { border-top: 1px solid #eaddd1; padding-top: 4px; }
.moment-social-comment { padding: 5px 6px; scroll-margin-top: 15px; overflow-wrap: anywhere; }
.moment-social-comment--focus { background: #f8dfcc; border-radius: 7px; }
.moment-social-comment div { white-space: pre-wrap; }
.moment-social-comment time { display: block; color: #786256; font-size: 11px; margin-top: 2px; }
.moment-comments-toggle { margin-left: -2px; }
@media (max-width: 680px) { .moment-social-button { min-height: 42px; } }
</style>
