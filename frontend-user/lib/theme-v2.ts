/**
 * Carbon Design v2 Theme — Ant Design 5 ConfigProvider tokens
 *
 * IBM Carbon Design Language applied to ABCHash.
 * Reference: https://carbondesignsystem.com
 */
import type { ThemeConfig } from 'antd'

export const carbonTheme: ThemeConfig = {
  token: {
    // ---- Typography ----
    fontFamily:
      "'IBM Plex Sans', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif",
    fontSize: 14,
    fontWeightStrong: 600,

    // ---- Colors ----
    colorPrimary: '#0f62fe',          // IBM Blue 60
    colorPrimaryHover: '#0043ce',     // IBM Blue 70
    colorPrimaryActive: '#002d9c',    // IBM Blue 80
    colorPrimaryBg: '#edf5ff',
    colorPrimaryBgHover: '#d0e2ff',
    colorPrimaryBorder: '#a6c8ff',
    colorPrimaryText: '#0f62fe',
    colorPrimaryTextHover: '#0043ce',

    colorSuccess: '#24a148',          // IBM Green 60
    colorWarning: '#f1c21b',          // IBM Yellow 50
    colorError: '#da1e28',            // IBM Red 60

    colorTextBase: '#161616',         // IBM Gray 100
    colorText: '#161616',
    colorTextSecondary: '#525252',    // IBM Gray 70
    colorTextTertiary: '#6f6f6f',    // IBM Gray 60
    colorTextQuaternary: '#a8a8a8',  // IBM Gray 40
    colorTextPlaceholder: '#a8a8a8',

    colorBgBase: '#ffffff',
    colorBgContainer: '#ffffff',
    colorBgLayout: '#f4f4f4',         // IBM Gray 10
    colorBgElevated: '#ffffff',
    colorBgSpotlight: '#161616',

    colorBorder: '#e0e0e0',
    colorBorderSecondary: '#f4f4f4',
    colorSplit: '#e0e0e0',

    colorFill: '#c6c6c6',
    colorFillSecondary: '#e0e0e0',
    colorFillTertiary: '#f4f4f4',

    // ---- Shape ----
    borderRadius: 0,                   // Carbon: sharp corners
    borderRadiusSM: 0,
    borderRadiusLG: 0,
    borderRadiusXS: 0,

    // ---- Sizing ----
    controlHeight: 40,                 // Carbon standard input height
    controlHeightSM: 32,
    controlHeightLG: 48,
    lineHeight: 1.5,
    padding: 16,
    paddingSM: 8,
    paddingLG: 24,
    paddingXS: 4,
    paddingContentHorizontal: 16,
    paddingContentVertical: 8,

    // ---- Motion ----
    motionDurationSlow: '0.2s',
    motionDurationMid: '0.15s',
    motionDurationFast: '0.1s',

    // ---- Wireframe (flat design — Carbon style) ----
    wireframe: false,
  },

  components: {
    Button: {
      controlHeight: 40,
      controlHeightSM: 32,
      controlHeightLG: 48,
      paddingContentHorizontal: 16,
      fontWeight: 600,
    },
    Input: {
      controlHeight: 40,
      controlHeightSM: 32,
      controlHeightLG: 48,
      paddingInline: 16,
    },
    Table: {
      headerBg: '#f4f4f4',
      headerColor: '#161616',
      rowHoverBg: '#edf5ff',
      borderColor: '#e0e0e0',
      fontSize: 14,
    },
    Card: {
      paddingLG: 24,
    },
    Menu: {
      itemBorderRadius: 0,
      subMenuItemBorderRadius: 0,
    },
    Select: {
      controlHeight: 40,
      borderRadius: 0,
    },
    Modal: {
      borderRadius: 0,
    },
    Tag: {
      borderRadius: 0,
    },
  },
}
