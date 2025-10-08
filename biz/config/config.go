package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	mongo "paper_tool_server/dal/mongo/db"

	"gopkg.in/yaml.v2"
)

const (
	productEnvConfigFilePath = "conf/config.yaml"
	devEnvConfigFilePath     = "conf/config.dev.yaml"
	testEnvConfigFilePath    = "conf/config.test.yaml"
)

var (
	serverGlobal            *ServerGlobalConfig
	agentSystemPromptConfig *AgentSystemPromptConfig
	modelConfigs            *ModelConfigs
)

type ModelConfigs struct {
	Doubao_Seed_1_6 struct {
		ProviderName string `json:"provider_name"`
		ModelConfig  struct {
			VolcengineMaasConfig struct {
				AuthMethod    string `json:"auth_method"`
				APIKey        string `json:"api_key"`
				EndpointHost  string `json:"endpoint_host"`
				EndpointID    string `json:"endpoint_id"`
				BaseModelName string `json:"base_model_name"`
				MaxTokens     int    `json:"max_tokens"`
			} `json:"volcengine_maas_config"`
		} `json:"model_config"`
	} `json:"Doubao-Seed-1.6"`
	Doubao_Seed_1_6_thinking struct {
		ProviderName string `json:"provider_name"`
		ModelConfig  struct {
			VolcengineMaasConfig struct {
				AuthMethod    string `json:"auth_method"`
				APIKey        string `json:"api_key"`
				EndpointHost  string `json:"endpoint_host"`
				EndpointID    string `json:"endpoint_id"`
				BaseModelName string `json:"base_model_name"`
				MaxTokens     int    `json:"max_tokens"`
			} `json:"volcengine_maas_config"`
		} `json:"model_config"`
	} `json:"Doubao-Seed-1.6-thinking"`
	Doubao_1_5_thinking_vision_pro struct {
		ProviderName string `json:"provider_name"`
		ModelConfig  struct {
			VolcengineMaasConfig struct {
				AuthMethod    string `json:"auth_method"`
				APIKey        string `json:"api_key"`
				EndpointHost  string `json:"endpoint_host"`
				EndpointID    string `json:"endpoint_id"`
				BaseModelName string `json:"base_model_name"`
				MaxTokens     int    `json:"max_tokens"`
			} `json:"volcengine_maas_config"`
		} `json:"model_config"`
	} `json:"Doubao-1.5-thinking-vision-pro"`
	Doubao_1_5_thinking_vision_pro_thinking struct {
		ProviderName string `json:"provider_name"`
		ModelConfig  struct {
			VolcengineMaasConfig struct {
				AuthMethod    string `json:"auth_method"`
				APIKey        string `json:"api_key"`
				EndpointHost  string `json:"endpoint_host"`
				EndpointID    string `json:"endpoint_id"`
				BaseModelName string `json:"base_model_name"`
				MaxTokens     int    `json:"max_tokens"`
			} `json:"volcengine_maas_config"`
		} `json:"model_config"`
	} `json:"Doubao-1.5-thinking-vision-pro-thinking"`
	Doubao_1_5_pro_32k struct {
		ProviderName string `json:"provider_name"`
		ModelConfig  struct {
			VolcengineMaasConfig struct {
				AuthMethod    string `json:"auth_method"`
				APIKey        string `json:"api_key"`
				EndpointHost  string `json:"endpoint_host"`
				EndpointID    string `json:"endpoint_id"`
				BaseModelName string `json:"base_model_name"`
				MaxTokens     int    `json:"max_tokens"`
			} `json:"volcengine_maas_config"`
		} `json:"model_config"`
	} `json:"Doubao-1.5-pro-32k"`
	Doubao_Seed_1_6_thinkingDoubao_1_5_thinking_pro struct {
		ProviderName string `json:"provider_name"`
		ModelConfig  struct {
			VolcengineMaasConfig struct {
				AuthMethod    string `json:"auth_method"`
				APIKey        string `json:"api_key"`
				EndpointHost  string `json:"endpoint_host"`
				EndpointID    string `json:"endpoint_id"`
				BaseModelName string `json:"base_model_name"`
				MaxTokens     int    `json:"max_tokens"`
			} `json:"volcengine_maas_config"`
		} `json:"model_config"`
	} `json:"Doubao-1.5-thinking-pro"`
	Ollama_llama3_2 struct {
		ProviderName string `json:"provider_name"`
		ModelConfig  struct {
			VolcengineMaasConfig struct {
				AuthMethod    string `json:"auth_method"`
				APIKey        string `json:"api_key"`
				EndpointHost  string `json:"endpoint_host"`
				EndpointID    string `json:"endpoint_id"`
				BaseModelName string `json:"base_model_name"`
				MaxTokens     int    `json:"max_tokens"`
			} `json:"volcengine_maas_config"`
		} `json:"model_config"`
	} `json:"Ollama-llama3.2"`
	Ollama_gemma3_27b struct {
		ProviderName string `json:"provider_name"`
		ModelConfig  struct {
			VolcengineMaasConfig struct {
				AuthMethod    string `json:"auth_method"`
				APIKey        string `json:"api_key"`
				EndpointHost  string `json:"endpoint_host"`
				EndpointID    string `json:"endpoint_id"`
				BaseModelName string `json:"base_model_name"`
				MaxTokens     int    `json:"max_tokens"`
			} `json:"volcengine_maas_config"`
		} `json:"model_config"`
	} `json:"Ollama-gemma3-27b"`
}

type AgentSystemPromptConfig struct {
	ExtractKnowledgeSystemPrompt  string `json:"extract_knowledge_system_prompt"`
	GenerateWritePlanSystemPrompt string `json:"generate_write_plan_system_prompt"`
	WriteReviewSystemPrompt       string `json:"write_review_system_prompt"`
}

type ExtractKnowledgeGraphMgrConfig struct {
	ModelName string `yaml:"ModelName"`
}

type ServerGlobalConfig struct {
	MongoDBConfig    *mongo.Config     `yaml:"MongoDBConfig"`
	ThreadPoolConfig *ThreadPoolConfig `yaml:"ThreadPoolConfig"`
	RAGConfig        *RAGConfig        `yaml:"RAGConfig"`
}

type RAGConfig struct {
	ChromaDBServerConfig *ChromaDBServerConfig `yaml:"ChromaDBServerConfig"`
}

type ChromaDBServerConfig struct {
	QueryKnowledgeURL          string `yaml:"QueryKnowledgeURL"`
	AddKnowledgeURL            string `yaml:"AddKnowledgeURL"`
	ParsePDFURL                string `yaml:"ParsePDFURL"`
	SearchArxivURL             string `yaml:"SearchArxivURL"`
	DefaultSearchArxivPageNum  int    `yaml:"DefaultSearchArxivPageNum"`
	DefaultSearchArxivPageSize int    `yaml:"DefaultSearchArxivPageSize"`
	MaxSearchArxivPageSize     int    `yaml:"MaxSearchArxivPageSize"`
	MinSearchArxivPageSize     int    `yaml:"MinSearchArxivPageSize"`
	MaxTopK                    int    `yaml:"MaxTopK"`
	MinTopK                    int    `yaml:"MinTopK"`
}

type ThreadPoolConfig struct {
	ChannelSize int `yaml:"ChannelSize"`
	WorkerNum   int `yaml:"WorkerNum"`
}

func GetServerGlobalConfig() *ServerGlobalConfig {
	return serverGlobal
}

func LoadServerGlobalConfig() error {
	config := &ServerGlobalConfig{}

	configPath := GetServerGlobalConfigPath()

	file, err := os.Open(configPath)
	if err != nil {
		return fmt.Errorf("failed to open config file: %v", err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(config); err != nil {
		return fmt.Errorf("failed to decode config file: %v", err)
	}

	serverGlobal = config

	log.Printf("serverGlobal config is %+v", serverGlobal)
	return nil
}

func GetServerGlobalConfigPath() string {
	if os.Getenv("DEBUG_CONFIG_PATH") != "" {
		log.Printf("DEBUG_CONFIG_PATH is %s", os.Getenv("DEBUG_CONFIG_PATH"))
		configFilePath := os.Getenv("DEBUG_CONFIG_PATH")

		return configFilePath
	}

	var configFilePath string
	var myServiceEnv string
	switch os.Getenv("MY_SERVICE_ENV") {
	case "dev":
		myServiceEnv = "dev"
		configFilePath = devEnvConfigFilePath
	case "test":
		myServiceEnv = "test"
		configFilePath = testEnvConfigFilePath
	case "prod":
		myServiceEnv = "prod"
		configFilePath = productEnvConfigFilePath
	default:
		myServiceEnv = "prod"
		configFilePath = productEnvConfigFilePath
	}
	log.Printf("Service Env is %s", myServiceEnv)

	workDir, err := os.Getwd()
	if err != nil {
		panic(fmt.Sprintf("load server config failed. err: %+v", err))
	}
	configPath := filepath.Join(workDir, configFilePath)
	return configPath
}

func GetAgentSystemPromptConfig() *AgentSystemPromptConfig {
	return agentSystemPromptConfig
}

func LoadAgentSystemPromptConfig() error {
	config := &AgentSystemPromptConfig{}

	configPaths := GetAgentSystemPromptConfigPath()
	for k, v := range configPaths {
		content, err := os.ReadFile(v)
		if err != nil {
			return fmt.Errorf("failed to read file: %v", err)
		}
		switch k {
		case "extract_knowledge_system_prompt":
			config.ExtractKnowledgeSystemPrompt = string(content)
		case "generate_write_plan_system_prompt":
			config.GenerateWritePlanSystemPrompt = string(content)
		case "write_review_system_prompt":
			config.WriteReviewSystemPrompt = string(content)
		}
	}
	agentSystemPromptConfig = config

	// log.Printf("agentSystemPromptConfig config is %+v", agentSystemPromptConfig)
	return nil
}

func GetAgentSystemPromptConfigPath() map[string]string {
	workDir, err := os.Getwd()
	if err != nil {
		panic(fmt.Sprintf("load server config failed. err: %+v", err))
	}

	agentSystemPromptConfigDir := filepath.Join(workDir, "conf/agent/prompt")
	extractKnowledgeSystemPromptConfigPath := filepath.Join(agentSystemPromptConfigDir, "extractor_knowledge.md")
	generateWritePlanSystemPromptConfigPath := filepath.Join(agentSystemPromptConfigDir, "review_planner.md")
	writeReviewSystemPromptConfigPath := filepath.Join(agentSystemPromptConfigDir, "review_writer.md")

	return map[string]string{
		"extract_knowledge_system_prompt":   extractKnowledgeSystemPromptConfigPath,
		"generate_write_plan_system_prompt": generateWritePlanSystemPromptConfigPath,
		"write_review_system_prompt":        writeReviewSystemPromptConfigPath,
	}
}

func GetModelConfigPath() string {
	workDir, err := os.Getwd()
	if err != nil {
		panic(fmt.Sprintf("load server config failed. err: %+v", err))
	}
	configPath := filepath.Join(workDir, "conf/model/model.json")
	return configPath
}

func GetModelConfig() *ModelConfigs {
	return modelConfigs
}

func LoadModelConfig() error {
	config := &ModelConfigs{}

	configPath := GetModelConfigPath()

	file, err := os.Open(configPath)
	if err != nil {
		return fmt.Errorf("failed to open config file: %v", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(config); err != nil {
		return fmt.Errorf("failed to decode config file: %v", err)
	}

	modelConfigs = config

	log.Printf("modelConfigs config is %+v", modelConfigs)
	return nil
}
