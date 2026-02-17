# API Examples

This file contains practical examples for testing all endpoints of the Design Service.

## Prerequisites

Set common variables for all requests:

```bash
export BASE_URL="http://localhost:8080"
export USER_ID="550e8400-e29b-41d4-a716-446655440000"
```

---

## 1. Design Workflow

### Step 1: Create a Design

```bash
curl -X POST $BASE_URL/designs \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "'$USER_ID'",
    "name": "My First Design",
    "canvas_json": {
      "version": "1.0",
      "objects": [
        {
          "type": "rect",
          "x": 100,
          "y": 100,
          "width": 200,
          "height": 150,
          "fill": "#FF5733"
        }
      ],
      "background": "#FFFFFF"
    }
  }'
```

**Save the returned `id` for next steps:**
```bash
export DESIGN_ID="<paste-id-here>"
```

### Step 2: Get the Design

```bash
curl -X GET $BASE_URL/designs/$DESIGN_ID
```

### Step 3: Update the Design

```bash
curl -X PUT $BASE_URL/designs/$DESIGN_ID \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Updated Design",
    "canvas_json": {
      "version": "1.0",
      "objects": [
        {
          "type": "circle",
          "x": 150,
          "y": 150,
          "radius": 75,
          "fill": "#3498DB"
        }
      ],
      "background": "#FFFFFF"
    }
  }'
```

### Step 4: Auto-save Changes

```bash
curl -X PATCH $BASE_URL/designs/$DESIGN_ID/autosave \
  -H "Content-Type: application/json" \
  -d '{
    "canvas_json": {
      "version": "1.0",
      "objects": [
        {
          "type": "circle",
          "x": 150,
          "y": 150,
          "radius": 100,
          "fill": "#E74C3C"
        }
      ],
      "background": "#F0F0F0"
    }
  }'
```

### Step 5: View Version History

```bash
curl -X GET "$BASE_URL/designs/$DESIGN_ID/versions?page=1&limit=10"
```

### Step 6: Duplicate the Design

```bash
curl -X POST $BASE_URL/designs/$DESIGN_ID/duplicate \
  -H "X-User-ID: $USER_ID"
```

### Step 7: Delete the Design

```bash
curl -X DELETE $BASE_URL/designs/$DESIGN_ID
```

---

## 2. Asset Management Workflow

### Upload an Image

**Create a test image first:**
```bash
# Create a simple 100x100 red PNG for testing
convert -size 100x100 xc:red test_image.png
```

**Upload the image:**
```bash
curl -X POST $BASE_URL/assets/upload \
  -H "X-User-ID: $USER_ID" \
  -F "file=@test_image.png" \
  -F "type=image"
```

**Save the asset ID:**
```bash
export ASSET_ID="<paste-asset-id-here>"
```

### Get Asset Details

```bash
curl -X GET $BASE_URL/assets/$ASSET_ID
```

### List All Assets

```bash
# List all assets
curl -X GET "$BASE_URL/assets?page=1&limit=10" \
  -H "X-User-ID: $USER_ID"

# List only images
curl -X GET "$BASE_URL/assets?type=image&page=1&limit=10" \
  -H "X-User-ID: $USER_ID"

# List only fonts
curl -X GET "$BASE_URL/assets?type=font&page=1&limit=10" \
  -H "X-User-ID: $USER_ID"
```

---

## 3. Template Workflow

### Create a Template

```bash
curl -X POST $BASE_URL/templates \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Business Card Template",
    "category": "business",
    "is_public": true,
    "canvas_json": {
      "version": "1.0",
      "width": 1050,
      "height": 600,
      "objects": [
        {
          "type": "rect",
          "x": 0,
          "y": 0,
          "width": 1050,
          "height": 600,
          "fill": "#2C3E50"
        },
        {
          "type": "text",
          "x": 525,
          "y": 200,
          "text": "COMPANY NAME",
          "fontSize": 48,
          "fill": "#FFFFFF",
          "fontFamily": "Arial",
          "textAlign": "center"
        }
      ]
    }
  }'
```

**Save the template ID:**
```bash
export TEMPLATE_ID="<paste-template-id-here>"
```

### Get Template

```bash
curl -X GET $BASE_URL/templates/$TEMPLATE_ID
```

### List All Templates

```bash
# All public templates
curl -X GET "$BASE_URL/templates?page=1&limit=10"

# Filter by category
curl -X GET "$BASE_URL/templates?category=business&page=1&limit=10"
```

---

## 4. Complete Workflow Example

Here's a complete workflow from creating a design to publishing it as a template:

```bash
#!/bin/bash

# 1. Create a new design
echo "Creating design..."
DESIGN_RESPONSE=$(curl -s -X POST $BASE_URL/designs \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "'$USER_ID'",
    "name": "Social Media Post",
    "canvas_json": {
      "version": "1.0",
      "width": 1080,
      "height": 1080,
      "objects": []
    }
  }')

DESIGN_ID=$(echo $DESIGN_RESPONSE | jq -r '.id')
echo "Design created with ID: $DESIGN_ID"

# 2. Auto-save with content
echo "Auto-saving design..."
curl -s -X PATCH $BASE_URL/designs/$DESIGN_ID/autosave \
  -H "Content-Type: application/json" \
  -d '{
    "canvas_json": {
      "version": "1.0",
      "width": 1080,
      "height": 1080,
      "objects": [
        {
          "type": "rect",
          "x": 0,
          "y": 0,
          "width": 1080,
          "height": 1080,
          "fill": "linear-gradient(#667eea, #764ba2)"
        }
      ]
    }
  }'

echo "Design auto-saved"

# 3. Check version history
echo "Version history:"
curl -s -X GET "$BASE_URL/designs/$DESIGN_ID/versions?page=1&limit=5" | jq

# 4. Upload an image asset
echo "Uploading image asset..."
ASSET_RESPONSE=$(curl -s -X POST $BASE_URL/assets/upload \
  -H "X-User-ID: $USER_ID" \
  -F "file=@test_image.png" \
  -F "type=image")

ASSET_ID=$(echo $ASSET_RESPONSE | jq -r '.id')
echo "Asset uploaded with ID: $ASSET_ID"

# 5. Create template from design
echo "Creating template..."
curl -s -X POST $BASE_URL/templates \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Social Media Template",
    "category": "social",
    "is_public": true,
    "canvas_json": {
      "version": "1.0",
      "width": 1080,
      "height": 1080,
      "objects": [
        {
          "type": "rect",
          "fill": "linear-gradient(#667eea, #764ba2)"
        }
      ]
    }
  }'

echo "Template created"
```

---

## 5. Testing Error Handling

### Invalid UUID

```bash
curl -X GET $BASE_URL/designs/invalid-uuid
# Expected: 400 Bad Request
```

### Design Not Found

```bash
curl -X GET $BASE_URL/designs/00000000-0000-0000-0000-000000000000
# Expected: 404 Not Found
```

### Invalid Canvas JSON (missing required fields)

```bash
curl -X POST $BASE_URL/designs \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "'$USER_ID'",
    "name": "Test",
    "canvas_json": {
      "invalid": "structure"
    }
  }'
# Expected: 500 Internal Server Error with validation error
```

### File Too Large (>10MB)

```bash
# Create a large file
dd if=/dev/zero of=large_file.bin bs=1M count=11

curl -X POST $BASE_URL/assets/upload \
  -H "X-User-ID: $USER_ID" \
  -F "file=@large_file.bin" \
  -F "type=image"
# Expected: 400 Bad Request - file too large

rm large_file.bin
```

### Invalid File Type

```bash
echo "test" > test.txt

curl -X POST $BASE_URL/assets/upload \
  -H "X-User-ID: $USER_ID" \
  -F "file=@test.txt" \
  -F "type=image"
# Expected: 500 Internal Server Error - invalid mime type

rm test.txt
```

---

## 6. Pagination Testing

### Create Multiple Designs

```bash
for i in {1..15}; do
  curl -s -X POST $BASE_URL/designs \
    -H "Content-Type: application/json" \
    -d '{
      "user_id": "'$USER_ID'",
      "name": "Design '$i'",
      "canvas_json": {
        "version": "1.0",
        "objects": []
      }
    }' > /dev/null
  echo "Created design $i"
done
```

### Test Pagination

```bash
# First page
curl -X GET "$BASE_URL/designs?page=1&limit=5" \
  -H "X-User-ID: $USER_ID" | jq '.total_count, .total_pages'

# Second page
curl -X GET "$BASE_URL/designs?page=2&limit=5" \
  -H "X-User-ID: $USER_ID" | jq '.data | length'
```

---

## 7. Health Check

```bash
curl -X GET $BASE_URL/health
# Expected: {"status":"healthy"}
```

---

## 8. Using HTTPie (Alternative to cURL)

If you prefer HTTPie (install with `pip install httpie`):

```bash
# Create design
http POST $BASE_URL/designs \
  user_id=$USER_ID \
  name="My Design" \
  canvas_json:='{"version":"1.0","objects":[]}'

# Get design
http GET $BASE_URL/designs/$DESIGN_ID

# Upload asset
http -f POST $BASE_URL/assets/upload \
  X-User-ID:$USER_ID \
  file@test_image.png \
  type=image
```

---

## 9. JavaScript/Fetch Examples

```javascript
// Create Design
const createDesign = async () => {
  const response = await fetch('http://localhost:8080/designs', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      user_id: '550e8400-e29b-41d4-a716-446655440000',
      name: 'My Design',
      canvas_json: {
        version: '1.0',
        objects: []
      }
    })
  });

  const design = await response.json();
  console.log('Design created:', design);
  return design;
};

// Auto-save
const autoSave = async (designId, canvasJson) => {
  const response = await fetch(`http://localhost:8080/designs/${designId}/autosave`, {
    method: 'PATCH',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ canvas_json: canvasJson })
  });

  return await response.json();
};

// Upload Image
const uploadImage = async (file, userId) => {
  const formData = new FormData();
  formData.append('file', file);
  formData.append('type', 'image');

  const response = await fetch('http://localhost:8080/assets/upload', {
    method: 'POST',
    headers: {
      'X-User-ID': userId
    },
    body: formData
  });

  return await response.json();
};
```

---

## Notes

- All timestamps are in RFC3339 format (e.g., `2024-01-15T10:30:00Z`)
- All IDs are UUIDs (version 4)
- Canvas JSON structure should include `version` and `objects` fields
- Maximum file size for uploads is 10MB
- Pagination limit is capped at 100 items per page
- Soft deletes mean designs are marked as `is_deleted=true` but not removed from database
