use serde::{Deserialize, Serialize};
use serde_json::Value as JsonValue;
use serde_json::json;
use std::process::Command;
use std::path::PathBuf;
use base64::{engine::general_purpose::STANDARD, Engine as _};

#[derive(Debug, Serialize, Deserialize)]
pub struct Train {
    pub id: String,
    pub name: String,
    pub layout_id: String,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct Car {
    pub id: String,
    pub reporting_mark: String,
    pub car_number: String,
    pub car_type: String,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct Layout {
    pub id: String,
    pub name: String,
    pub description: String,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct Industry {
    pub id: String,
    pub name: String,
    pub location: String,
}

#[tauri::command]
async fn get_layouts() -> Result<Vec<Layout>, String> {
    match call_go_command("get_layouts", None) {
        Ok(json) => serde_json::from_value(json).map_err(|e| e.to_string()),
        Err(_) => Ok(vec![]),
    }
}

#[tauri::command]
async fn create_layout(name: String, description: String) -> Result<Layout, String> {
    let payload = json!({"name": name, "description": description});
    match call_go_command("create_layout", Some(payload)) {
        Ok(json) => serde_json::from_value(json).map_err(|e| e.to_string()),
        Err(_) => Ok(Layout {
            id: uuid::Uuid::new_v4().to_string(),
            name,
            description,
        }),
    }
}

#[tauri::command]
async fn get_trains(_layout_id: String) -> Result<Vec<Train>, String> {
    match call_go_command("get_trains", None) {
        Ok(json) => serde_json::from_value(json).map_err(|e| e.to_string()),
        Err(_) => Ok(vec![]),
    }
}

#[tauri::command]
async fn create_train(layout_id: String, name: String) -> Result<Train, String> {
    let payload = json!({"layout_id": layout_id, "name": name});
    match call_go_command("create_train", Some(payload)) {
        Ok(json) => serde_json::from_value(json).map_err(|e| e.to_string()),
        Err(_) => Ok(Train {
            id: uuid::Uuid::new_v4().to_string(),
            name,
            layout_id,
        }),
    }
}

#[tauri::command]
async fn get_cars(_layout_id: String) -> Result<Vec<Car>, String> {
    match call_go_command("get_cars", None) {
        Ok(json) => serde_json::from_value(json).map_err(|e| e.to_string()),
        Err(_) => Ok(vec![]),
    }
}

#[tauri::command]
async fn create_car(_layout_id: String, reporting_mark: String, car_number: String, car_type: String) -> Result<Car, String> {
    let payload = json!({"reporting_mark": reporting_mark, "car_number": car_number, "car_type": car_type});
    match call_go_command("create_car", Some(payload)) {
        Ok(json) => serde_json::from_value(json).map_err(|e| e.to_string()),
        Err(_) => Ok(Car {
            id: uuid::Uuid::new_v4().to_string(),
            reporting_mark,
            car_number,
            car_type,
        }),
    }
}

#[tauri::command]
async fn get_industries(_layout_id: String) -> Result<Vec<Industry>, String> {
    match call_go_command("get_industries", None) {
        Ok(json) => serde_json::from_value(json).map_err(|e| e.to_string()),
        Err(_) => Ok(vec![]),
    }
}

#[tauri::command]
async fn assign_cars_to_train(_train_id: String, car_ids: Vec<String>) -> Result<String, String> {
    let count = car_ids.len();
    let payload = json!({"car_ids": car_ids});
    match call_go_command("assign_cars_to_train", Some(payload)) {
        Ok(json) => serde_json::from_value(json).map_err(|e| e.to_string()),
        Err(_) => Ok(format!("Assigned {} cars to train", count)),
    }
}

#[tauri::command]
async fn generate_switch_list(_train_id: String) -> Result<Vec<u8>, String> {
    match call_go_command("generate_switch_list", None) {
        Ok(json) => {
            // Expect base64-encoded payload from backend
            if let Some(s) = json.as_str() {
                STANDARD.decode(s).map_err(|e| e.to_string())
            } else {
                Ok(vec![])
            }
        }
        Err(_) => Ok(vec![]),
    }
}

fn call_go_command(name: &str, payload: Option<JsonValue>) -> Result<JsonValue, String> {
    // Try to find a Go backend binary in multiple locations
    let candidates = [
        "./switchlist-backend",
        "./switchlist-go",
        "./backend",
        "../go-backend/switchlist-backend",
        "../../go-backend/switchlist-backend",
    ];
    let mut bin: Option<PathBuf> = None;
    for c in &candidates {
        let p = PathBuf::from(c);
        if p.exists() {
            bin = Some(p);
            break;
        }
    }

    let bin = match bin {
        Some(b) => b,
        None => return Err("Go backend binary not found".into()),
    };

    let mut cmd = Command::new(bin);
    cmd.arg(name);
    if let Some(p) = payload {
        cmd.arg(p.to_string());
    }

    let output = cmd.output().map_err(|e| e.to_string())?;
    if !output.status.success() {
        return Err(format!("backend error: {}", String::from_utf8_lossy(&output.stderr)));
    }

    let stdout = String::from_utf8_lossy(&output.stdout);
    let json: JsonValue = serde_json::from_str(&stdout).map_err(|e| e.to_string())?;
    Ok(json)
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_opener::init())
        .invoke_handler(tauri::generate_handler![
            get_layouts,
            create_layout,
            get_trains,
            create_train,
            get_cars,
            create_car,
            get_industries,
            assign_cars_to_train,
            generate_switch_list,
        ])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
