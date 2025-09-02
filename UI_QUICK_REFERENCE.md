# TAILWIND UI QUICK REFERENCE - PRIVYCS 2.0
# ULTRATHINK: Instant Component Access for Development

**🚨 CRITICAL: ui-templates/ ist in .gitignore - NICHT committen!**

---

## ⚡ INSTANT ACCESS PATTERNS

### 🏠 **MAIN LAYOUT**
```
Shell: shells/sidebar_layouts/brand_sidebar_with_header.vue
Nav: navigation/sidebar_navigation/brand.vue
Header: headings/page_headings/with_meta_and_actions.vue
```

### 📊 **DASHBOARD ESSENTIALS**
```
Stats Cards: data_display/stats/with_trending.vue
Main Cards: layouts/cards/card_with_header_and_footer.vue
Data Tables: lists/tables/with_avatars_and_multi-line_content.vue
Progress: navigation/progress_bars/progress_bar.vue
```

### 🔐 **AUTHENTICATION & SECURITY**
```
Login Form: forms/signin_and_registration/simple_card.vue
User Profile: overlays/drawers/user_profile_example.vue
MFA Input: forms/input_groups/input_with_leading_icon_and_trailing_button.vue
Security Alerts: feedback/alerts/with_actions.vue
```

### 🌐 **VPN MANAGEMENT**
```
Server List: lists/stacked_lists/with_badges_buttons_and_actions_menu.vue
Connection Status: elements/badges/with_border_and_dot.vue
Config Forms: forms/form_layouts/two-column_with_cards.vue
Network Stats: data_display/stats/simple_in_cards.vue
```

### 📋 **FORMS & INPUTS**
```
Standard Form: forms/form_layouts/two-column_with_cards.vue
Text Input: forms/input_groups/input_with_label_and_help_text.vue
Select Menu: forms/select_menus/simple_custom.vue
Toggle Switch: forms/toggles/with_left_label_and_description.vue
Action Panel: forms/action_panels/with_button_on_right.vue
```

### 🔘 **BUTTONS & ACTIONS**
```
Primary: elements/buttons/primary_buttons.vue
Secondary: elements/buttons/secondary_buttons.vue  
With Icons: elements/buttons/buttons_with_leading_icons.vue
Button Groups: elements/button_grpoups/with_dropdown.vue
```

### 📱 **MODALS & OVERLAYS**
```
Standard Modal: overlays/modal_dialogs/centered_with_wide_buttons.vue
Side Drawer: overlays/drawers/with_branded_header.vue
Notifications: overlays/notifications/with_actions_below.vue
```

### 🧭 **NAVIGATION**
```
Tabs: navigation/tabs/tabs_with_underline_and_icons.vue
Breadcrumbs: navigation/breadcrumbs/simple_with_chevrons.vue
Pagination: navigation/pagination/centered_page_numbers.vue
```

### 📊 **DATA DISPLAY**
```
User Tables: lists/tables/with_checkboxes.vue
Activity Feed: lists/feeds/with_multiple_item_types.vue
Grid Cards: lists/grid_lists/contact_cards.vue
Description Lists: data_display/description_lists/left-aligned_in_card.vue
```

### 🔔 **FEEDBACK**
```
Success Alert: feedback/alerts/with_dismiss_button.vue
Error Alert: feedback/alerts/with_actions.vue
Empty State: feedback/empty_states/with_recommendations.vue
```

### 🏷️ **STATUS & INDICATORS**
```
Status Badge: elements/badges/with_border_and_dot.vue
User Avatar: elements/avatars/circular_avatars_with_top_notofications.vue
Progress Steps: navigation/progress_bars/circles_with_text.vue
```

---

## 🎨 COMPONENT COMBINATIONS

### **User Management Dashboard**
```
Layout: shells/sidebar_layouts/brand_sidebar_with_header.vue
+ Header: headings/page_headings/with_actions_and_breadcrumbs.vue
+ Stats: data_display/stats/simple_in_cards.vue  
+ Table: lists/tables/with_checkboxes.vue
+ Modal: overlays/modal_dialogs/centered_with_wide_buttons.vue
```

### **VPN Server Configuration**
```
Layout: forms/form_layouts/two-column_with_cards.vue
+ Inputs: forms/input_groups/input_with_label_and_help_text.vue
+ Selects: forms/select_menus/simple_custom.vue
+ Toggles: forms/toggles/with_left_label_and_description.vue
+ Actions: forms/action_panels/with_button_on_right.vue
```

### **Real-time Monitoring**
```
Header: headings/section_headings/with_tabs.vue
+ Stats: data_display/stats/with_trending.vue
+ Progress: navigation/progress_bars/progress_bar.vue
+ Feed: lists/feeds/with_multiple_item_types.vue
+ Alerts: feedback/alerts/with_actions.vue
```

### **Authentication Flow**
```
Login: forms/signin_and_registration/simple_card.vue
+ MFA: forms/input_groups/input_with_leading_icon_and_trailing_button.vue
+ Profile Setup: overlays/drawers/user_profile_example.vue
+ Success: feedback/alerts/with_dismiss_button.vue
```

---

## 🚀 DEVELOPMENT WORKFLOW

### **1. COMPONENT SELECTION**
1. Check this quick reference first
2. Review full catalog if needed: `TAILWIND_COMPONENTS_CATALOG.md`
3. Copy component path: `ui-templates/[category]/[component].vue`

### **2. IMPLEMENTATION**
1. Copy Vue component code from ui-templates
2. Adapt for Vue 3 Composition API if needed
3. Customize colors/branding for Privycs
4. Add TypeScript types as required
5. Integration with Pinia store if needed

### **3. CUSTOMIZATION PATTERNS**
```vue
<!-- Brand Colors -->
bg-indigo-600 → bg-blue-600 (Privycs Blue)
text-indigo-600 → text-blue-600

<!-- Enterprise Styling -->
Add enterprise-grade spacing
Include accessibility attributes
Add security-focused UI patterns
```

---

## 🎯 PRIVYCS-SPECIFIC USAGE

### **Enterprise VPN Platform Colors**
- **Primary:** Blue (#0F172A, #1E40AF, #3B82F6)
- **Secondary:** Gray (#64748B, #94A3B8, #CBD5E1)  
- **Success:** Green (#059669, #10B981)
- **Warning:** Amber (#D97706, #F59E0B)
- **Danger:** Red (#DC2626, #EF4444)
- **Info:** Cyan (#0891B2, #06B6D4)

### **Security-First UI Patterns**
- Always show connection status clearly
- Use badges for security levels
- Progress indicators for security scans
- Clear action confirmations for sensitive operations
- Audit trail displays for compliance

### **Responsive Enterprise Design**
- Desktop-first for admin interfaces
- Mobile-friendly for user dashboards
- Progressive enhancement
- Accessibility compliance (WCAG 2.1)

---

**TOTAL: 300+ Components Ready for Privycs 2.0 Development**
**LOCATION: `/ui-templates/` (Private - Not in Git)**
**STATUS: Cataloged and Ready for ULTRATHINK Development**